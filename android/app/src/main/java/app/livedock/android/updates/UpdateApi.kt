package app.livedock.android.updates

import app.livedock.android.managed.ManagedAuthException
import app.livedock.android.managed.ManagedException
import app.livedock.android.managed.ManagedOfflineException
import app.livedock.android.managed.ManagedServer
import app.livedock.android.managed.ManagedSession
import org.json.JSONException
import org.json.JSONObject
import java.io.ByteArrayOutputStream
import java.io.File
import java.io.FileOutputStream
import java.io.IOException
import java.io.InputStream
import java.net.URL
import java.security.MessageDigest
import javax.net.ssl.HttpsURLConnection
import javax.net.ssl.SSLException

internal data class UpdateResponse(
    val update: UpdateInfo?,
    val compatible: Boolean?,
    val available: Boolean,
    val reason: String
)

internal data class DownloadedUpdate(
    val file: File,
    val sha256: String,
    val sizeBytes: Long
)

internal class UpdateApi(private val appVersion: String) {

    fun fetch(session: ManagedSession): UpdateResponse {
        val server = ManagedServer.parse(session.serverBase)
        val response = request(server, "/api/v1/devices/updates", "GET", session.accessToken, null)
        when {
            response.code == 200 -> return parseResponse(parseObject(response.body))
            response.code == 404 -> throw UpdateUnsupportedException()
            response.code == 401 || response.code == 403 -> throw authError(response)
            else -> throw ManagedException("Não foi possível consultar atualizações (HTTP ${response.code}).")
        }
    }

    /** Returns false for an old Server without the telemetry endpoint. */
    fun report(
        session: ManagedSession,
        installed: InstalledApp,
        androidVersion: String,
        androidSdk: Int,
        state: String
    ): Boolean {
        val server = ManagedServer.parse(session.serverBase)
        val body = JSONObject().apply {
            put("installed_version_name", installed.versionName)
            put("installed_version_code", installed.versionCode)
            put("android_version", androidVersion)
            put("android_sdk", androidSdk)
            put("state", state)
        }
        val response = request(server, "/api/v1/devices/update-status", "POST", session.accessToken, body)
        return when {
            response.code == 200 -> true
            response.code == 404 -> false
            response.code == 401 || response.code == 403 -> throw authError(response)
            else -> false
        }
    }

    fun download(
        session: ManagedSession,
        update: UpdateInfo,
        destination: File,
        onProgress: (downloaded: Long, total: Long) -> Unit,
        cancelled: () -> Boolean
    ): DownloadedUpdate {
        val server = ManagedServer.parse(session.serverBase)
        val path = update.downloadPath ?: "/api/v1/devices/updates/${update.id}/download"
        val url = URL(server.apiUrl(path))
        if (!url.protocol.equals("https", ignoreCase = true)) {
            throw ManagedException("A atualização exige HTTPS.")
        }
        val connection = try {
            url.openConnection() as? HttpsURLConnection
        } catch (_: IOException) {
            throw ManagedOfflineException()
        } ?: throw ManagedException("A atualização exige HTTPS.")
        var output: FileOutputStream? = null
        var success = false
        try {
            connection.requestMethod = "GET"
            connection.instanceFollowRedirects = false
            connection.useCaches = false
            connection.connectTimeout = 15_000
            connection.readTimeout = 30_000
            connection.setRequestProperty("Accept", "application/vnd.android.package-archive")
            connection.setRequestProperty("Accept-Encoding", "identity")
            connection.setRequestProperty("User-Agent", "LiveDockAPP/$appVersion")
            connection.setRequestProperty("Authorization", "Bearer ${session.accessToken}")
            val code = connection.responseCode
            if (code == 401 || code == 403) throw authError(ApiResponse(code, readLimited(connection.errorStream)))
            if (code == 404 || code == 410 || code == 409) {
                throw UpdateUnavailableException("A atualização não está mais disponível.")
            }
            if (code != 200) {
                throw UpdateUnavailableException("O servidor recusou o download (HTTP $code).")
            }
            val contentLength = connection.contentLengthLong
            if (contentLength > update.sizeBytes || contentLength > UPDATE_MAX_APK_BYTES) {
                throw UpdateUnavailableException("O APK é maior que o tamanho informado.")
            }
            destination.parentFile?.mkdirs()
            output = FileOutputStream(destination)
            val input = connection.inputStream
            val digest = MessageDigest.getInstance("SHA-256")
            val buffer = ByteArray(64 * 1024)
            var total = 0L
            var lastBytes = 0L
            var lastTime = System.currentTimeMillis()
            while (true) {
                if (cancelled()) throw UpdateCancelledException()
                val read = input.read(buffer)
                if (read < 0) break
                total += read
                if (total > update.sizeBytes || total > UPDATE_MAX_APK_BYTES) {
                    throw UpdateUnavailableException("O APK excede o tamanho autorizado.")
                }
                output.write(buffer, 0, read)
                digest.update(buffer, 0, read)
                val now = System.currentTimeMillis()
                if (total - lastBytes >= 256 * 1024L || now - lastTime >= 250L) {
                    onProgress(total, update.sizeBytes)
                    lastBytes = total
                    lastTime = now
                }
            }
            output.flush()
            output.fd.sync()
            output.close()
            output = null
            if (total != update.sizeBytes) {
                throw UpdateUnavailableException("O download foi truncado.")
            }
            val actual = digest.digest().joinToString("") { "%02x".format(it) }
            if (actual != update.sha256) {
                throw UpdateUnavailableException("O SHA-256 do APK não corresponde ao informado.")
            }
            onProgress(total, update.sizeBytes)
            success = true
            return DownloadedUpdate(destination, actual, total)
        } catch (error: SSLException) {
            throw ManagedException("Certificado TLS inválido ou não confiável.")
        } catch (error: UpdateCancelledException) {
            throw error
        } catch (error: ManagedException) {
            throw error
        } catch (error: IOException) {
            throw ManagedOfflineException()
        } finally {
            runCatching { output?.close() }
            connection.disconnect()
            if (!success) destination.delete()
        }
    }

    private fun parseResponse(json: JSONObject): UpdateResponse {
        val updateJson = json.optJSONObject("update")
        val update = updateJson?.let(UpdateJson::parse)
        if (!json.has("update") || (!json.isNull("update") && update == null)) {
            throw ManagedException("Metadados de atualização inválidos.")
        }
        val compatible = if (json.has("compatible") && !json.isNull("compatible")) {
            json.optBoolean("compatible", true)
        } else {
            null
        }
        return UpdateResponse(
            update = update,
            compatible = compatible,
            available = json.optBoolean("available", false),
            reason = json.optString("reason").take(64)
        )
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
            throw ManagedException("O modo gerenciado exige HTTPS.")
        }
        val connection = try {
            url.openConnection() as? HttpsURLConnection
        } catch (_: IOException) {
            throw ManagedOfflineException()
        } ?: throw ManagedException("O modo gerenciado exige HTTPS.")
        try {
            connection.requestMethod = method
            connection.instanceFollowRedirects = false
            connection.useCaches = false
            connection.connectTimeout = 10_000
            connection.readTimeout = 15_000
            connection.setRequestProperty("Accept", "application/json")
            connection.setRequestProperty("User-Agent", "LiveDockAPP/$appVersion")
            if (bearer != null) connection.setRequestProperty("Authorization", "Bearer $bearer")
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
                throw ManagedException("O servidor respondeu com redirecionamento.")
            }
            return ApiResponse(code, text)
        } catch (error: SSLException) {
            throw ManagedException("Certificado TLS inválido ou não confiável.")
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
            val output = ByteArrayOutputStream()
            val buffer = ByteArray(8 * 1024)
            var total = 0L
            while (true) {
                val read = input.read(buffer)
                if (read < 0) break
                total += read
                if (total > UPDATE_MAX_RESPONSE_BYTES) {
                    throw ManagedException("Resposta do servidor excede o limite.")
                }
                output.write(buffer, 0, read)
            }
            output.toString(Charsets.UTF_8.name())
        }
    }

    private fun parseObject(body: String): JSONObject = try {
        JSONObject(body)
    } catch (_: JSONException) {
        throw ManagedException("Resposta inválida do servidor.")
    }

    private fun authError(response: ApiResponse): Exception {
        val code = runCatching {
            JSONObject(response.body).getJSONObject("error").optString("code")
        }.getOrDefault("")
        val message = when (code) {
            "device_revoked" -> "Este dispositivo foi revogado."
            "user_disabled" -> "Usuário desativado."
            "token_expired", "unauthorized", "invalid_token" -> "Sessão do dispositivo expirada."
            else -> "A sessão gerenciada não autoriza esta operação."
        }
        return if (code.isNotEmpty()) {
            ManagedAuthException(code, message)
        } else {
            ManagedAuthException("unauthorized", message)
        }
    }

    private data class ApiResponse(val code: Int, val body: String)
}
