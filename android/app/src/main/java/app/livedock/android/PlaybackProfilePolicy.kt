package app.livedock.android

/**
 * MAIN/SUB policy shared by the individual screen and each grid slot.
 *
 * The policy is pure Kotlin: it decides the profile and the next action, while
 * the activity owns players, surfaces, handlers and network calls. Time is
 * always supplied by the caller so the transitions are deterministic in tests.
 */

internal enum class StreamProfile { MAIN, SUB }

internal enum class PlaybackMode { INDIVIDUAL, GRID }

internal enum class PlaybackFailure { TRANSIENT, AUTHENTICATION, AUTHORIZATION, UNSUPPORTED }

internal enum class PlaybackAction { START, RESTART, FALLBACK, KEEP, RETRY, STOP }

internal data class PlaybackDecision(
    val action: PlaybackAction,
    val target: StreamProfile?,
    val audioOn: Boolean,
    val reason: String,
    val message: String? = null
)

internal const val PROFILE_RECOVERY_COOLDOWN_MS = 300_000L
internal const val PROFILE_RECOVERY_MAX_COOLDOWN_MS = 1_800_000L
internal const val AUDIO_RECOVERY_ATTEMPTS = 2
private const val MAX_RECOVERY_FAILURES = 4

internal fun preferredProfile(mode: PlaybackMode, profiles: Set<StreamProfile>): StreamProfile? =
    when (mode) {
        PlaybackMode.INDIVIDUAL -> listOf(StreamProfile.MAIN, StreamProfile.SUB)
            .firstOrNull { it in profiles }
        PlaybackMode.GRID -> listOf(StreamProfile.SUB, StreamProfile.MAIN)
            .firstOrNull { it in profiles }
    }

internal fun profileLabel(profile: StreamProfile): String = when (profile) {
    StreamProfile.MAIN -> "MAIN"
    StreamProfile.SUB -> "SUB"
}

internal fun profileRecoveryCooldownMs(failures: Int): Long {
    val exponent = failures.coerceIn(1, MAX_RECOVERY_FAILURES) - 1
    return (PROFILE_RECOVERY_COOLDOWN_MS shl exponent).coerceAtMost(PROFILE_RECOVERY_MAX_COOLDOWN_MS)
}

internal class PlaybackProfilePolicy(
    initialMode: PlaybackMode,
    private val profiles: Set<StreamProfile>
) {
    var mode: PlaybackMode = initialMode
        private set

    var preferred: StreamProfile? = preferredProfile(initialMode, profiles)
        private set

    var effective: StreamProfile? = null
        private set

    var audioRequested: Boolean = false
        private set

    /** Profile that last exposed a compatible audio track. */
    var audioProfile: StreamProfile? = null
        private set

    /** True only while the effective profile was changed to obtain audio. */
    var audioFallback: Boolean = false
        private set

    /** Non-preferred profile used temporarily for transport or audio. */
    var fallback: StreamProfile? = null
        private set

    /** Temporary user override for the current single-camera view. */
    var manualProfile: StreamProfile? = null
        private set

    var lastFailure: PlaybackFailure? = null
        private set

    private val unsupported = mutableSetOf<StreamProfile>()
    private val audioTried = mutableSetOf<StreamProfile>()
    private var alternateTried = false
    private var recovering = false
    private var recoveryFailures = 0
    private var desiredBlockedUntil = 0L
    private var audioRecoveryAttempts = 0

    fun available(profile: StreamProfile): Boolean = profile in profiles

    fun other(profile: StreamProfile): StreamProfile? = when (profile) {
        StreamProfile.MAIN -> StreamProfile.SUB.takeIf { available(it) }
        StreamProfile.SUB -> StreamProfile.MAIN.takeIf { available(it) }
    }

    /**
     * Starts a fresh playback session at the mode's preferred profile. Audio is
     * off unless the caller explicitly preserves a request (foreground resume).
     */
    fun start(keepAudio: Boolean = false): PlaybackDecision {
        resetEpisode()
        if (!keepAudio) {
            audioRequested = false
            audioProfile = null
            audioTried.clear()
        } else {
            // A new player has not reported tracks yet.
            audioProfile = null
        }
        manualProfile = null
        preferred = preferredProfile(mode, profiles)
        effective = preferred
        val target = preferred ?: return stop("Nenhum stream disponível para este modo.")
        return PlaybackDecision(PlaybackAction.START, target, audioRequested, "start")
    }

    /** Maximize (individual) and restore (grid) are user intent changes. */
    fun setMode(newMode: PlaybackMode): PlaybackDecision {
        if (newMode == mode) return keep(audioRequested)
        mode = newMode
        manualProfile = null
        preferred = preferredProfile(mode, profiles)
        resetTransportEpisode()
        audioTried.clear()
        audioProfile = null
        val target = preferred ?: return stop("Nenhum stream disponível para este modo.")
        if (target == effective && effective != null) {
            if (audioRequested) audioProfile = target
            return keep(audioRequested, "Modo alterado; perfil ${profileLabel(target)} mantido.")
        }
        effective = target
        return PlaybackDecision(
            PlaybackAction.RESTART,
            target,
            audioRequested,
            "mode",
            "Modo alterado; reproduzindo ${profileLabel(target)}."
        )
    }

    /**
     * Applies a temporary manual MAIN/SUB choice to the current single-camera
     * view. It is not persisted and is cleared by [start] or [setMode].
     */
    fun requestManual(profile: StreamProfile): PlaybackDecision {
        if (!available(profile)) return keep(audioRequested, "Perfil indisponível.")
        val current = effective
        manualProfile = profile
        preferred = profile
        resetTransportEpisode()
        audioTried.clear()
        audioProfile = null
        if (current == profile) {
            return keep(audioRequested, "Reproduzindo ${profileLabel(profile)}.")
        }
        effective = profile
        return PlaybackDecision(
            PlaybackAction.RESTART,
            profile,
            audioRequested,
            "manual-profile",
            "Alternado manualmente para ${profileLabel(profile)}."
        )
    }

    fun canToggleProfile(): Boolean =
        StreamProfile.MAIN in profiles && StreamProfile.SUB in profiles

    /** Drops a temporary manual choice when the view is no longer eligible. */
    fun clearManual(): PlaybackDecision {
        if (manualProfile == null) return keep(audioRequested)
        manualProfile = null
        preferred = preferredProfile(mode, profiles)
        resetTransportEpisode()
        audioTried.clear()
        audioProfile = null
        val target = preferred ?: return keep(audioRequested)
        if (target == effective) return keep(audioRequested)
        effective = target
        return PlaybackDecision(
            PlaybackAction.RESTART,
            target,
            audioRequested,
            "manual-reset",
            "Retornando ao perfil padrão ${profileLabel(target)}."
        )
    }

    /**
     * Toggles the user's audio intent. Whether the current profile really has
     * audio is confirmed by [onTracksChanged] after the player reports tracks.
     */
    fun toggleAudio(): PlaybackDecision = if (audioRequested) disableAudio() else requestAudio()

    private fun requestAudio(): PlaybackDecision {
        val target = effective ?: preferred ?: return stop("Nenhum stream disponível.")
        audioRequested = true
        audioProfile = target
        audioTried.clear()
        audioRecoveryAttempts = 0
        audioFallback = false
        return keep(true)
    }

    fun disableAudio(): PlaybackDecision {
        val switchedForAudio = audioFallback
        audioRequested = false
        audioProfile = null
        audioTried.clear()
        audioRecoveryAttempts = 0
        audioFallback = false
        val current = effective
        val target = preferred?.takeIf {
            available(it) && it !in unsupported
        }
        if (switchedForAudio && target != null && target != current) {
            // Only a profile changed solely for audio returns on mute. A
            // transport fallback keeps playing until normal recovery.
            fallback = current?.takeIf { it != preferred }
            alternateTried = false
            recovering = false
            recoveryFailures = 0
            desiredBlockedUntil = 0L
            effective = target
            return PlaybackDecision(
                PlaybackAction.RESTART,
                target,
                false,
                "audio-off",
                "Áudio desativado; retornando a ${profileLabel(target)}."
            )
        }
        return keep(false, "Áudio desativado.")
    }

    /**
     * Called whenever Media3 reports the current track list. In the grid, a
     * SUB without audio may move to MAIN to obtain audio. In the individual
     * screen MAIN is never abandoned only because of audio; the button reports
     * that the stream has no compatible audio instead.
     */
    fun onTracksChanged(hasAudio: Boolean): PlaybackDecision {
        val current = effective ?: return keep(false)
        if (!audioRequested) return keep(false)
        if (hasAudio) {
            audioProfile = current
            audioTried.clear()
            audioRecoveryAttempts = 0
            return keep(true)
        }
        audioProfile = null
        audioTried.add(current)
        val manualSub = manualProfile == StreamProfile.SUB && current == StreamProfile.SUB
        if (mode == PlaybackMode.GRID || manualSub) {
            val alternate = other(current)?.takeIf {
                available(it) && it !in audioTried && it !in unsupported
            }
            if (alternate != null) {
                effective = alternate
                audioProfile = alternate
                audioFallback = alternate != preferred
                if (alternate != preferred) fallback = alternate
                audioTried.add(alternate)
                return PlaybackDecision(
                    PlaybackAction.RESTART,
                    alternate,
                    true,
                    "audio-fallback",
                    "SUB sem áudio compatível; usando MAIN para áudio."
                )
            }
        }
        audioRequested = false
        audioTried.clear()
        audioFallback = false
        return keep(
            false,
            if (mode == PlaybackMode.GRID || manualSub) "Este stream não expõe áudio compatível."
            else "O perfil atual não expõe áudio compatível."
        )
    }

    fun onFailure(
        failure: PlaybackFailure,
        now: Long,
        detail: String? = null
    ): PlaybackDecision {
        lastFailure = failure
        val current = effective ?: preferred ?: return stop(
            detail ?: "Nenhum stream disponível."
        )
        return when (failure) {
            PlaybackFailure.AUTHENTICATION,
            PlaybackFailure.AUTHORIZATION -> terminalAuthorizationFailure(failure, detail)
            PlaybackFailure.UNSUPPORTED -> unsupportedFailure(current, detail)
            PlaybackFailure.TRANSIENT -> transientFailure(current, now)
        }
    }

    /**
     * Called after 30 s of stable playback. The transport episode that started
     * with a failure ends on the preferred profile; a temporary fallback is
     * retried only after the cooldown and never while it carries audio.
     */
    fun onStable(now: Long): PlaybackDecision {
        val current = effective ?: return keep(false)
        if (current == preferred) {
            resetTransportEpisode()
            return keep(audioRequested)
        }
        // Never disturb a pending or confirmed audio request with a profile
        // recovery. Disabling audio or a failure resolves it explicitly.
        if (audioRequested) return keep(audioProfile == current)
        if (fallback == current && now >= desiredBlockedUntil) {
            val target = preferred?.takeIf {
                available(it) && it !in unsupported
            } ?: return keep(audioRequested)
            if (target == current) return keep(audioRequested)
            recovering = true
            effective = target
            return PlaybackDecision(
                PlaybackAction.RESTART,
                target,
                audioRequested,
                "profile-recovery",
                "Recuperando ${profileLabel(target)} após " +
                    "${STABLE_PLAYBACK_MS / 1000}s estável em ${profileLabel(current)}."
            )
        }
        return keep(audioRequested)
    }

    /** Enables the grid audio button when the alternate profile may carry audio. */
    fun canFallbackForAudio(): Boolean {
        if (mode != PlaybackMode.GRID || audioRequested) return false
        val current = effective ?: return false
        val alternate = other(current) ?: return false
        return alternate !in unsupported
    }

    /**
     * A 401/403 is a decision about the identity, device or permission, not a
     * transport failure. The alternate MAIN/SUB profile must never be used to
     * bypass an authorization denial.
     */
    private fun terminalAuthorizationFailure(
        failure: PlaybackFailure,
        detail: String?
    ): PlaybackDecision {
        audioRequested = false
        audioProfile = null
        audioTried.clear()
        audioFallback = false
        fallback = null
        recovering = false
        return stop(
            detail ?: when (failure) {
                PlaybackFailure.AUTHENTICATION -> "Credencial rejeitada ou expirada."
                else -> "Acesso negado a este stream."
            }
        )
    }

    private fun unsupportedFailure(
        current: StreamProfile,
        detail: String?
    ): PlaybackDecision {
        unsupported.add(current)
        audioRequested = false
        audioProfile = null
        audioTried.clear()
        audioFallback = false
        val alternate = other(current)?.takeIf {
            available(it) && it !in unsupported
        }
        if (alternate != null) {
            fallback = alternate.takeIf { it != preferred }
            effective = alternate
            alternateTried = true
            recovering = false
            return PlaybackDecision(
                PlaybackAction.RESTART,
                alternate,
                false,
                "codec-fallback",
                (detail ?: "Codec não suportado em ${profileLabel(current)}") +
                    "; tentando ${profileLabel(alternate)}."
            )
        }
        return stop(detail ?: "Codec ou decoder não suportado neste dispositivo.")
    }

    private fun transientFailure(current: StreamProfile, now: Long): PlaybackDecision {
        if (audioRequested && audioProfile == current && current != preferred) {
            audioRecoveryAttempts += 1
            if (audioRecoveryAttempts <= AUDIO_RECOVERY_ATTEMPTS) {
                return PlaybackDecision(
                    PlaybackAction.RETRY,
                    current,
                    true,
                    "audio-retry",
                    "Falha temporária no áudio de ${profileLabel(current)}; tentando novamente."
                )
            }
            audioRequested = false
            audioProfile = null
            audioTried.clear()
            audioRecoveryAttempts = 0
            audioFallback = false
            val target = preferred?.takeIf {
                available(it) && it !in unsupported
            } ?: fallback?.takeIf {
                available(it) && it !in unsupported
            } ?: current
            if (target != current) {
                rememberFallback(target, current)
                effective = target
                return PlaybackDecision(
                    PlaybackAction.RESTART,
                    target,
                    false,
                    "audio-exhausted",
                    "Áudio interrompido após falhas; retornando a ${profileLabel(target)}."
                )
            }
            return PlaybackDecision(
                PlaybackAction.RETRY,
                current,
                false,
                "audio-exhausted",
                "Áudio interrompido após falhas."
            )
        }

        if (recovering) {
            recovering = false
            val knownGood = fallback?.takeIf {
                it != current && available(it) && it !in unsupported
            }
            if (knownGood != null) {
                recoveryFailures = (recoveryFailures + 1).coerceAtMost(MAX_RECOVERY_FAILURES)
                desiredBlockedUntil = now + profileRecoveryCooldownMs(recoveryFailures)
                if (audioRequested) {
                    audioRequested = false
                    audioProfile = null
                    audioTried.clear()
                    audioFallback = false
                }
                effective = knownGood
                return PlaybackDecision(
                    PlaybackAction.FALLBACK,
                    knownGood,
                    false,
                    "recovery-failed",
                    "${profileLabel(current)} indisponível; mantendo ${profileLabel(knownGood)} " +
                        "por ${profileRecoveryCooldownMs(recoveryFailures) / 60_000} min."
                )
            }
            return PlaybackDecision(
                PlaybackAction.RETRY,
                current,
                audioRequested,
                "recovery-failed-retry"
            )
        }

        if (!alternateTried) {
            val alternate = other(current)?.takeIf {
                available(it) && it !in unsupported
            }
            if (alternate != null && alternate != current) {
                alternateTried = true
                rememberFallback(alternate, current)
                effective = alternate
                if (audioRequested && audioProfile == current) audioProfile = null
                return PlaybackDecision(
                    PlaybackAction.FALLBACK,
                    alternate,
                    audioRequested,
                    "fallback",
                    "${profileLabel(current)} indisponível; usando ${profileLabel(alternate)}."
                )
            }
        }

        val preferredProbe = preferred?.takeIf {
            it != current && available(it) && it !in unsupported &&
                now >= desiredBlockedUntil
        }
        val fallbackProbe = fallback?.takeIf {
            it != current && available(it) && it !in unsupported
        }
        val target = when {
            current == fallback && preferredProbe != null -> preferredProbe
            current == preferred && fallbackProbe != null -> fallbackProbe
            current != preferred && current != fallback && preferredProbe != null -> preferredProbe
            else -> current
        }
        if (target != current) {
            rememberFallback(target, current)
            effective = target
            return PlaybackDecision(
                PlaybackAction.RETRY,
                target,
                audioRequested,
                "alternate-retry"
            )
        }
        return PlaybackDecision(PlaybackAction.RETRY, current, audioRequested, "retry")
    }

    private fun rememberFallback(target: StreamProfile, previous: StreamProfile) {
        fallback = when {
            target != preferred -> target
            previous != preferred -> previous
            else -> fallback
        }
    }

    private fun resetEpisode() {
        resetTransportEpisode()
        audioTried.clear()
    }

    private fun resetTransportEpisode() {
        fallback = null
        alternateTried = false
        recovering = false
        recoveryFailures = 0
        desiredBlockedUntil = 0L
        audioRecoveryAttempts = 0
        audioFallback = false
        unsupported.clear()
        lastFailure = null
    }

    private fun keep(audioOn: Boolean, message: String? = null): PlaybackDecision =
        PlaybackDecision(PlaybackAction.KEEP, effective, audioOn, "keep", message)

    private fun stop(message: String): PlaybackDecision =
        PlaybackDecision(PlaybackAction.STOP, effective, false, "stop", message)
}
