package app.livedock.android

import java.io.BufferedInputStream
import java.io.ByteArrayOutputStream
import java.io.EOFException
import java.io.IOException
import java.io.InputStream
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.Socket
import javax.net.SocketFactory

/**
 * Media3 1.4.1 rewrites the session on 301/302 and resolves track URIs from SDP.
 * Enforce the boundary on the control socket before Media3 consumes or emits
 * those messages. Leave RTP and RTSP authentication to Media3.
 */
internal class RtspSocketPolicy(private val endpoint: RtspEndpoint) : SocketFactory() {
    @Volatile
    var blocked = false
        private set

    override fun createSocket(host: String, port: Int): Socket {
        if (blocked || endpoint.scheme != "rtsp" ||
            host.trim('[', ']').lowercase() != endpoint.host.trim('[', ']') || port != endpoint.port
        ) reject()

        val socket = ControlSocket()
        try {
            socket.connect(InetSocketAddress(host, port), 5_000)
            return socket
        } catch (e: IOException) {
            runCatching { socket.close() }
            throw e
        }
    }

    private inner class ControlSocket : Socket() {
        private val incoming by lazy { RtspControlInput(super.getInputStream(), ::reject) }
        private val outgoing by lazy {
            val output = super.getOutputStream()
            object : java.io.OutputStream() {
                override fun close() = output.close()

                override fun write(b: Int) = reject()

                override fun write(bytes: ByteArray, offset: Int, length: Int) {
                    try {
                        if (blocked || !permitsRequest(bytes, offset, length)) reject()
                    } catch (e: IOException) {
                        runCatching { this@ControlSocket.close() }
                        throw e
                    }
                    output.write(bytes, offset, length)
                }
            }
        }

        override fun getInputStream(): InputStream = incoming
        override fun getOutputStream(): java.io.OutputStream = outgoing
    }

    // Only the hostname overload carries the originally approved host.
    override fun createSocket(): Socket = reject()
    override fun createSocket(host: String, port: Int, local: InetAddress, localPort: Int): Socket = reject()
    override fun createSocket(host: InetAddress, port: Int): Socket = reject()
    override fun createSocket(host: InetAddress, port: Int, local: InetAddress, localPort: Int): Socket = reject()

    internal fun permitsRequest(bytes: ByteArray, offset: Int, length: Int): Boolean {
        if (length !in 1..16_384) return false
        val message = String(bytes, offset, length, Charsets.UTF_8)
        val end = message.indexOf("\r\n\r\n")
        if (end != message.length - 4 || end < 0) return false
        val lines = message.substring(0, end).split("\r\n")
        // Reject malformed or folded output, including embedded bare CR/LF.
        if (lines.any { line -> line.any { it.isISOControl() } } ||
            lines.drop(1).any { !HEADER_NAME.matches(it.substringBefore(':')) || ':' !in it }
        ) return false
        val parts = lines.first().split(' ')
        if (parts.size != 3 || parts[2] != "RTSP/1.0") return false
        val target = runCatching { RtspEndpoint.parse(parts[1]) }.getOrNull() ?: return false
        if (target.credentials != null) return false
        return when (parts[0]) {
            "SETUP" -> endpoint.permitsTrack(target.endpoint)
            "OPTIONS", "DESCRIBE", "PLAY", "PAUSE", "TEARDOWN" -> target.endpoint.url == endpoint.url
            else -> false
        }
    }

    private fun reject(): Nothing {
        blocked = true
        throw IOException("Sessão RTSP bloqueada pela política de origem")
    }
}

private val HEADER_NAME = Regex("[A-Za-z0-9_-]+")
private val LENGTH_HEADER = Regex("Content-Length:[ \t]?(\\d+)", RegexOption.IGNORE_CASE)
private val RESPONSE_LINE = Regex("RTSP/1\\.0 ([0-9]{3}) .+")

/** Reads bounded response headers. Bodies and interleaved RTP/RTCP pass through byte-for-byte. */
internal class RtspControlInput(input: InputStream, private val reject: () -> Nothing) : InputStream() {
    private val input = BufferedInputStream(input)
    private var header = ByteArray(0)
    private var headerOffset = 0
    private var payloadRemaining = 0

    override fun read(): Int {
        if (!prepare()) return -1
        if (headerOffset < header.size) return header[headerOffset++].toInt() and 0xff
        val byte = readRequired()
        payloadRemaining--
        return byte
    }

    override fun read(dest: ByteArray, offset: Int, length: Int): Int {
        require(offset >= 0 && length >= 0 && offset <= dest.size - length)
        if (length == 0) return 0
        if (!prepare()) return -1
        if (headerOffset < header.size) {
            val count = minOf(length, header.size - headerOffset)
            header.copyInto(dest, offset, headerOffset, headerOffset + count)
            headerOffset += count
            return count
        }
        val count = input.read(dest, offset, minOf(length, payloadRemaining))
        if (count < 0) throw EOFException()
        payloadRemaining -= count
        return count
    }

    override fun close() = input.close()

    private fun prepare(): Boolean {
        if (headerOffset < header.size || payloadRemaining > 0) return true
        val first = input.read()
        if (first < 0) return false
        headerOffset = 0
        if (first == '$'.code) {
            val channel = readRequired()
            val high = readRequired()
            val low = readRequired()
            header = byteArrayOf(first.toByte(), channel.toByte(), high.toByte(), low.toByte())
            payloadRemaining = (high shl 8) or low
        } else {
            header = readHeaders(first)
        }
        return true
    }

    private fun readHeaders(first: Int): ByteArray {
        val bytes = ByteArrayOutputStream()
        bytes.write(first)
        var tail = first
        while (tail != 0x0d0a0d0a) {
            if (bytes.size() >= 16_384) reject()
            val byte = readRequired()
            bytes.write(byte)
            tail = (tail shl 8) or byte
        }
        val content = bytes.toByteArray()
        val lines = String(content, 0, content.size - 4, Charsets.UTF_8).split("\r\n")
        val status = RESPONSE_LINE.matchEntire(lines.first())?.groupValues?.get(1)?.toInt() ?: reject()
        if (status in 300..399) reject()
        var bodyLength: Int? = null
        var sdp = false
        for (line in lines.drop(1)) {
            if (':' !in line || !HEADER_NAME.matches(line.substringBefore(':')) ||
                line.any { it.isISOControl() && it != '\t' }
            ) reject()
            if (line.contains("Content-Length:", ignoreCase = true)) {
                val value = LENGTH_HEADER.matchEntire(line)?.groupValues?.get(1)?.toIntOrNull()
                if (bodyLength != null || value == null || value !in 0..262_144) reject()
                bodyLength = value
            }
            if (line.startsWith("Content-Type:", ignoreCase = true) &&
                line.contains("application/sdp", ignoreCase = true)
            ) sdp = true
        }
        val length = bodyLength ?: 0
        if (status == 200 && sdp && length > 0) {
            val body = ByteArray(length)
            var offset = 0
            while (offset < length) {
                val count = input.read(body, offset, length - offset)
                if (count < 0) throw EOFException()
                offset += count
            }
            val normalized = normalizeSdpSessionName(String(body, Charsets.UTF_8)).toByteArray(Charsets.UTF_8)
            val headerText = String(content, 0, content.size - 4, Charsets.UTF_8)
                .replace(LENGTH_HEADER, "Content-Length: ${normalized.size}")
            payloadRemaining = 0
            return headerText.toByteArray(Charsets.UTF_8) + "\r\n\r\n".toByteArray(Charsets.UTF_8) + normalized
        }
        payloadRemaining = length
        return content
    }

    private fun readRequired() = input.read().also { if (it < 0) throw EOFException() }
}
