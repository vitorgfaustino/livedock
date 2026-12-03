package app.livedock.android.managed

import app.livedock.android.RtspEndpoint
import org.json.JSONArray
import org.json.JSONException
import org.json.JSONObject
import java.io.ByteArrayOutputStream
import java.io.IOException
import java.io.InputStream
import java.net.HttpURLConnection
import java.net.URL
import java.time.Instant
import java.time.OffsetDateTime
import javax.net.ssl.HttpsURLConnection
import javax.net.ssl.SSLException

internal class ManagedApi(private val appVersion: String) : ManagedRemote {

    override fun register(
        server: ManagedServer,
        username: String,
        password: String,
        deviceName: String
    ): ManagedSession {
        val body = JSONObject().apply {
            put("username", username)
            put("password", password)
            put("device_name", deviceName)
            put("app_version", appVersion)
        }
        val response = request(server, "/api/v1/devices/register", "POST", null, body)
        if (response.code != 201) throw apiError(response)
        val json = parseObject(response.body)
        return parseSession(server, json, previous = null, requirePlaybackPassword = true)
    }

    override fun refresh(session: ManagedSession): ManagedSession {
        val server = ManagedServer.parse(session.serverBase)
        val body = JSONObject().put("refresh_token", session.refreshToken)
        val response = request(server, "/api/v1/devices/token", "POST", null, body)
        if (response.code != 200) throw apiError(response)
        return parseSession(server, parseObject(response.body), previous = session, requirePlaybackPassword = false)
    }

    override fun catalog(session: ManagedSession): ManagedCatalog {
        val server = ManagedServer.parse(session.serverBase)
        val response = request(server, "/api/v1/devices/catalog", "GET", session.accessToken, null)
        if (response.code != 200) throw apiError(response)
        return parseCatalog(parseObject(response.body))
    }

    override fun disconnect(session: ManagedSession) {
        val server = ManagedServer.parse(session.serverBase)
        val response = request(server, "/api/v1/devices/disconnect", "POST", session.accessToken, null)
        if (response.code != 204 && response.code != 200 && response.code != 401) {
            throw apiError(response)
        }
    }

    private fun parseSession(
        server: ManagedServer,
        json: JSONObject,
        previous: ManagedSession?,
        requirePlaybackPassword: Boolean
    ): ManagedSession {
        val apiVersion = json.optInt("api_version", 0)
        if (apiVersion != 1) throw ManagedException("Versão de API do servidor incompatível.")
        val device = json.getJSONObject("device")
        val user = json.getJSONObject("user")
        val api = json.getJSONObject("api")
        val playback = json.getJSONObject("playback")
        val deviceId = device.getString("id")
        if (previous != null && deviceId != previous.deviceId) {
            throw ManagedException("Resposta de renovação inválida.")
        }
        val accessToken = api.getString("access_token")
        val refreshToken = api.getString("refresh_token")
        val playbackPassword = playback.optString("password").ifEmpty {
            previous?.playbackPassword.orEmpty()
        }
        if (accessToken.isEmpty() || refreshToken.isEmpty()) {
            throw ManagedException("Credenciais do dispositivo inválidas.")
        }
        if (requirePlaybackPassword && playbackPassword.isEmpty()) {
            throw ManagedException("Credencial de reprodução ausente.")
        }
        return ManagedSession(
            serverBase = server.baseUrl,
            deviceId = deviceId,
            deviceName = device.optString("name", previous?.deviceName.orEmpty()).take(120),
            username = user.optString("username", previous?.username.orEmpty()).take(64),
            accessToken = accessToken,
            accessExpiresAt = parseTime(api.getString("access_expires_at")),
            refreshToken = refreshToken,
            refreshExpiresAt = parseTime(api.getString("refresh_expires_at")),
            playbackUsername = playback.optString("username", previous?.playbackUsername.orEmpty()),
            playbackPassword = playbackPassword,
            playbackExpiresAt = parseTime(playback.getString("expires_at"))
        )
    }

    private fun parseCatalog(json: JSONObject): ManagedCatalog {
        if (json.optInt("api_version", 0) != 1) {
            throw ManagedException("Versão de API do servidor incompatível.")
        }
        val catalogJson = json.getJSONObject("catalog")
        val playback = json.optJSONObject("playback")
        val camerasJson = catalogJson.optJSONArray("cameras") ?: JSONArray()
        val cameras = buildList {
            for (index in 0 until camerasJson.length()) {
                val item = camerasJson.optJSONObject(index) ?: continue
                val id = item.optString("id")
                val name = item.optString("name")
                val path = item.optString("path")
                val endpoint = item.optString("endpoint")
                if (id.isEmpty() || name.isEmpty() || path.isEmpty() || endpoint.isEmpty()) continue
                // The managed player accepts only credential-free RTSP gateway endpoints.
                val parsed = runCatching { RtspEndpoint.parse(endpoint) }.getOrNull() ?: continue
                if (parsed.endpoint.scheme != "rtsp" || parsed.credentials != null) continue
                add(
                    ManagedCamera(
                        id = id.take(256),
                        name = name.take(120),
                        enabled = item.optBoolean("enabled", false),
                        path = path.take(256),
                        endpoint = parsed.endpoint.url,
                        main = parseStream(item.optJSONObject("main")),
                        sub = parseStream(item.optJSONObject("sub"))
                    )
                )
            }
        }
        return ManagedCatalog(
            version = catalogJson.optString("version").take(64),
            fetchedAtMillis = System.currentTimeMillis(),
            cameras = cameras,
            playbackExpiresAt = playback?.optString("expires_at")
                ?.takeIf { it.isNotEmpty() }
                ?.let(::parseTime)
                ?: 0L,
            protocols = parseManagedProtocols(json.optJSONObject("protocols"))
        )
    }

    private fun parseStream(json: JSONObject?): ManagedStream? {
        if (json == null) return null
        val path = json.optString("path")
        val endpoint = json.optString("endpoint")
        if (path.isEmpty() || endpoint.isEmpty()) return null
        val parsed = runCatching { RtspEndpoint.parse(endpoint) }.getOrNull() ?: return null
        if (parsed.endpoint.scheme != "rtsp" || parsed.credentials != null) return null
        return ManagedStream(path.take(256), parsed.endpoint.url)
    }

    private fun request(
        server: ManagedServer,
        path: String,
        method: String,
        bearer: String?,
        body: JSONObject?
    ): ApiResponse {
        val url = URL(server.apiUrl(path))
        if (!url.protocol.equals("https", ignoreCase = true)) {
            throw ManagedInputException("O modo gerenciado exige HTTPS.")
        }
        val connection = try {
            url.openConnection() as? HttpsURLConnection
        } catch (_: IOException) {
            throw ManagedOfflineException()
        } ?: throw ManagedInputException("O modo gerenciado exige HTTPS.")
        try {
            connection.requestMethod = method
            connection.instanceFollowRedirects = false
            connection.useCaches = false
            connection.connectTimeout = 10_000
            connection.readTimeout = 15_000
            connection.setRequestProperty("Accept", "application/json")
            connection.setRequestProperty("User-Agent", "LiveDockAPP/$appVersion")
            if (bearer != null) {
                connection.setRequestProperty("Authorization", "Bearer $bearer")
            }
            if (body != null) {
                val bytes = body.toString().toByteArray(Charsets.UTF_8)
                connection.doOutput = true
                connection.setRequestProperty("Content-Type", "application/json")
                connection.setFixedLengthStreamingMode(bytes.size)
                connection.outputStream.use { it.write(bytes) }
            }
            val code = connection.responseCode
            val stream = if (code in 200..299) connection.inputStream else connection.errorStream
            val text = readLimited(stream)
            if (code in 300..399) {
                throw ManagedException("O servidor respondeu com redirecionamento. Use o endereço HTTPS final.")
            }
            return ApiResponse(code, text)
        } catch (error: SSLException) {
            throw ManagedInputException("Certificado TLS inválido ou não confiável.")
        } catch (error: ManagedException) {
            throw error
        } catch (_: IOException) {
            throw ManagedOfflineException()
        } finally {
            connection.disconnect()
        }
    }

    private fun readLimited(stream: InputStream?): String {
        if (stream == null) return ""
        return stream.use { input ->
            val buffer = ByteArray(8 * 1024)
            val output = ByteArrayOutputStream()
            var total = 0
            while (true) {
                val read = input.read(buffer)
                if (read < 0) break
                total += read
                if (total > 512 * 1024) throw ManagedException("Resposta do servidor excede o limite.")
                output.write(buffer, 0, read)
            }
            output.toString(Charsets.UTF_8.name())
        }
    }

    private fun apiError(response: ApiResponse): ManagedException {
        val code = runCatching {
            JSONObject(response.body).getJSONObject("error").optString("code")
        }.getOrDefault("")
        val message = when (code) {
            "invalid_credentials" -> "Usuário ou senha inválidos."
            "device_limit" -> "Limite de dispositivos ativos atingido. Revogue um dispositivo no servidor."
            "https_required" -> "O servidor exige HTTPS."
            "device_revoked" -> "Este dispositivo foi revogado. Conecte novamente."
            "user_disabled" -> "Usuário desativado."
            "refresh_expired" -> "Sessão expirada. Conecte novamente."
            "invalid_refresh", "invalid_token", "unauthorized" -> "Sessão inválida. Conecte novamente."
            "token_expired" -> "Renove a credencial do dispositivo."
            "rate_limited" -> "Muitas tentativas. Aguarde e tente novamente."
            "invalid_json", "content_type", "invalid_device" -> "O servidor recusou a solicitação."
            else -> "O servidor recusou a solicitação (HTTP ${response.code})."
        }
        return if (code in AUTH_CODES) ManagedAuthException(code, message) else ManagedException(message)
    }

    private fun parseObject(body: String): JSONObject = try {
        JSONObject(body)
    } catch (_: JSONException) {
        throw ManagedException("Resposta inválida do servidor.")
    }

    private fun parseTime(value: String): Long = try {
        Instant.parse(value).toEpochMilli()
    } catch (_: Exception) {
        try {
            OffsetDateTime.parse(value).toInstant().toEpochMilli()
        } catch (_: Exception) {
            throw ManagedException("Data inválida na resposta do servidor.")
        }
    }

    private data class ApiResponse(val code: Int, val body: String)

    private companion object {
        val AUTH_CODES = setOf(
            "invalid_credentials", "device_limit", "https_required", "device_revoked",
            "user_disabled", "refresh_expired", "invalid_refresh", "invalid_token",
            "unauthorized", "token_expired"
        )
    }
}
