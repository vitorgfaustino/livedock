package app.livedock.android

/**
 * MediaMTX publishes an empty SDP session line (`s=`) when a source has no
 * session name. RFC 4566 requires a non-empty value and Media3 1.8 rejects the
 * response before it can create the RTSP timeline. Keep the workaround at the
 * boundary: only the session line changes, codecs and transport are untouched.
 */
internal fun normalizeSdpSessionName(sdp: String, name: String = "LiveDock"): String {
    val safeName = name.ifBlank { "LiveDock" }
    return sdp.replace(Regex("(?m)^s=[^\\r\\n]*"), "s=$safeName")
}
