package app.livedock.android.standalone

import app.livedock.android.RtspCredentials
import app.livedock.android.RtspEndpoint
import java.util.UUID

internal data class Camera(
    val id: UUID,
    val name: String,
    val enabled: Boolean,
    val order: Int,
    val createdAtMillis: Long,
    val updatedAtMillis: Long
)

internal enum class SourceRole { SINGLE, MAIN, SUB }

internal data class VideoSource(
    val id: UUID,
    val cameraId: UUID,
    val role: SourceRole,
    val name: String?,
    val enabled: Boolean,
    val order: Int,
    val hasCredential: Boolean
)

internal sealed interface SourceConnection {
    data object Missing : SourceConnection
    data object Disabled : SourceConnection
    data object UnsupportedTransport : SourceConnection
    data object Unavailable : SourceConnection
    class Ready(val endpoint: RtspEndpoint, val credentials: RtspCredentials?) : SourceConnection
}

internal enum class PanelLayout(val slots: Int) {
    SINGLE(1), TWO(2), THREE(3), FOUR(4), SIX(6), NINE(9), TWELVE(12);

    companion object {
        fun fromSlots(slots: Int) = entries.first { it.slots == slots }
    }
}

internal data class Panel(val id: UUID, val name: String, val layout: PanelLayout)
internal data class PanelItem(val cameraId: UUID, val preferredSourceId: UUID? = null)

internal fun validateCatalogName(name: String) {
    require(name.isNotBlank() && name.length <= 120 && name.none(Char::isISOControl))
}
