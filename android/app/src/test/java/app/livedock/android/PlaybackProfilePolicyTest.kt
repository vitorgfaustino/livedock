package app.livedock.android

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class PlaybackProfilePolicyTest {

    private fun policy(
        mode: PlaybackMode,
        vararg profiles: StreamProfile
    ) = PlaybackProfilePolicy(mode, profiles.toSet())

    private fun individual(vararg profiles: StreamProfile) =
        policy(PlaybackMode.INDIVIDUAL, *profiles)

    private fun grid(vararg profiles: StreamProfile) =
        policy(PlaybackMode.GRID, *profiles)

    @Test
    fun individualPrefersMainAndFallsBackToSub() {
        val policy = individual(StreamProfile.MAIN, StreamProfile.SUB)
        val start = policy.start()
        assertEquals(PlaybackAction.START, start.action)
        assertEquals(StreamProfile.MAIN, start.target)
        assertEquals(StreamProfile.MAIN, policy.effective)

        val failure = policy.onFailure(PlaybackFailure.TRANSIENT, 0)
        assertEquals(PlaybackAction.FALLBACK, failure.action)
        assertEquals(StreamProfile.SUB, failure.target)
        assertEquals(StreamProfile.SUB, policy.effective)
        assertEquals(StreamProfile.SUB, policy.fallback)

        val recovery = policy.onStable(30_000L)
        assertEquals(PlaybackAction.RESTART, recovery.action)
        assertEquals(StreamProfile.MAIN, recovery.target)
    }

    @Test
    fun individualReturnsToSubWhenMainRecoveryFailsAndBlocksFlapping() {
        val policy = individual(StreamProfile.MAIN, StreamProfile.SUB)
        policy.start()
        policy.onFailure(PlaybackFailure.TRANSIENT, 0)
        policy.onStable(30_000L)
        val failedRecovery = policy.onFailure(PlaybackFailure.TRANSIENT, 31_000L)
        assertEquals(PlaybackAction.FALLBACK, failedRecovery.action)
        assertEquals(StreamProfile.SUB, failedRecovery.target)

        assertEquals(PlaybackAction.KEEP, policy.onStable(60_000L).action)
        assertEquals(PlaybackAction.RETRY, policy.onFailure(PlaybackFailure.TRANSIENT, 61_000L).action)
        assertEquals(
            PlaybackAction.RESTART,
            policy.onStable(31_000L + PROFILE_RECOVERY_COOLDOWN_MS).action
        )
    }

    @Test
    fun gridPrefersSubAndRecoversSubAfterMainFallback() {
        val policy = grid(StreamProfile.MAIN, StreamProfile.SUB)
        val start = policy.start()
        assertEquals(StreamProfile.SUB, start.target)

        val failure = policy.onFailure(PlaybackFailure.TRANSIENT, 0)
        assertEquals(PlaybackAction.FALLBACK, failure.action)
        assertEquals(StreamProfile.MAIN, failure.target)

        val recovery = policy.onStable(30_000L)
        assertEquals(PlaybackAction.RESTART, recovery.action)
        assertEquals(StreamProfile.SUB, recovery.target)
    }

    @Test
    fun gridAudioMovesToMainOnlyWhenSubHasNoAudio() {
        val policy = grid(StreamProfile.MAIN, StreamProfile.SUB)
        policy.start()

        assertEquals(PlaybackAction.KEEP, policy.toggleAudio().action)
        val noAudio = policy.onTracksChanged(false)
        assertEquals(PlaybackAction.RESTART, noAudio.action)
        assertEquals(StreamProfile.MAIN, noAudio.target)
        assertTrue(noAudio.audioOn)

        val audio = policy.onTracksChanged(true)
        assertEquals(PlaybackAction.KEEP, audio.action)
        assertTrue(audio.audioOn)
        assertEquals(StreamProfile.MAIN, policy.audioProfile)

        val mute = policy.toggleAudio()
        assertEquals(PlaybackAction.RESTART, mute.action)
        assertEquals(StreamProfile.SUB, mute.target)
        assertFalse(mute.audioOn)
        assertEquals(StreamProfile.SUB, policy.effective)
    }

    @Test
    fun gridAudioStaysOnSubWhenSubHasCompatibleAudio() {
        val policy = grid(StreamProfile.MAIN, StreamProfile.SUB)
        policy.start()
        policy.toggleAudio()
        assertTrue(policy.onTracksChanged(true).audioOn)
        assertEquals(StreamProfile.SUB, policy.audioProfile)

        val mute = policy.toggleAudio()
        assertEquals(PlaybackAction.KEEP, mute.action)
        assertFalse(mute.audioOn)
        assertEquals(StreamProfile.SUB, policy.effective)
    }

    @Test
    fun individualAudioDoesNotAbandonMain() {
        val policy = individual(StreamProfile.MAIN, StreamProfile.SUB)
        policy.start()
        policy.toggleAudio()
        val decision = policy.onTracksChanged(false)
        assertEquals(PlaybackAction.KEEP, decision.action)
        assertEquals(StreamProfile.MAIN, decision.target)
        assertFalse(decision.audioOn)
        assertFalse(policy.audioRequested)
    }

    @Test
    fun audioFallbackRetriesTwiceThenReturnsToVideoProfileMuted() {
        val policy = grid(StreamProfile.MAIN, StreamProfile.SUB)
        policy.start()
        policy.toggleAudio()
        assertEquals(StreamProfile.MAIN, policy.onTracksChanged(false).target)

        val first = policy.onFailure(PlaybackFailure.TRANSIENT, 0)
        assertEquals(PlaybackAction.RETRY, first.action)
        assertTrue(first.audioOn)
        val second = policy.onFailure(PlaybackFailure.TRANSIENT, 1)
        assertEquals(PlaybackAction.RETRY, second.action)
        assertTrue(second.audioOn)

        val exhausted = policy.onFailure(PlaybackFailure.TRANSIENT, 2)
        assertEquals(PlaybackAction.RESTART, exhausted.action)
        assertEquals(StreamProfile.SUB, exhausted.target)
        assertFalse(exhausted.audioOn)
        assertFalse(policy.audioRequested)
    }

    @Test
    fun authenticationIsTerminalAndNeverFallsBackToSub() {
        val policy = individual(StreamProfile.MAIN, StreamProfile.SUB)
        policy.start()
        val denied = policy.onFailure(PlaybackFailure.AUTHENTICATION, 0, "401")
        assertEquals(PlaybackAction.STOP, denied.action)
        assertEquals("401", denied.message)
        assertEquals(StreamProfile.MAIN, policy.effective)
        assertNull(policy.fallback)
        assertFalse(policy.audioRequested)
    }

    @Test
    fun authorizationIsTerminalAndNeverFallsBackToSub() {
        val policy = grid(StreamProfile.MAIN, StreamProfile.SUB)
        policy.start()
        val denied = policy.onFailure(PlaybackFailure.AUTHORIZATION, 0, "403")
        assertEquals(PlaybackAction.STOP, denied.action)
        assertEquals("403", denied.message)
        assertEquals(StreamProfile.SUB, policy.effective)
        assertNull(policy.fallback)
    }

    @Test
    fun authorizationDenialTurnsAudioOffWithoutAlternateProfile() {
        val policy = grid(StreamProfile.MAIN, StreamProfile.SUB)
        policy.start()
        policy.toggleAudio()
        assertEquals(StreamProfile.MAIN, policy.onTracksChanged(false).target)
        assertTrue(policy.onTracksChanged(true).audioOn)

        val denied = policy.onFailure(PlaybackFailure.AUTHORIZATION, 1, "403")
        assertEquals(PlaybackAction.STOP, denied.action)
        assertFalse(policy.audioRequested)
        assertNull(policy.audioProfile)
        assertEquals(StreamProfile.MAIN, policy.effective)
    }

    @Test
    fun unsupportedCodecFallsBackOnceThenStops() {
        val policy = individual(StreamProfile.MAIN, StreamProfile.SUB)
        policy.start()
        val first = policy.onFailure(PlaybackFailure.UNSUPPORTED, 0, "H.265")
        assertEquals(PlaybackAction.RESTART, first.action)
        assertEquals(StreamProfile.SUB, first.target)

        val second = policy.onFailure(PlaybackFailure.UNSUPPORTED, 1, "H.265")
        assertEquals(PlaybackAction.STOP, second.action)
    }

    @Test
    fun singleProfileOnlyRetriesAndAuthenticationStops() {
        val policy = individual(StreamProfile.MAIN)
        policy.start()
        val retry = policy.onFailure(PlaybackFailure.TRANSIENT, 0)
        assertEquals(PlaybackAction.RETRY, retry.action)
        assertEquals(StreamProfile.MAIN, retry.target)

        val auth = policy.onFailure(PlaybackFailure.AUTHENTICATION, 1)
        assertEquals(PlaybackAction.STOP, auth.action)
    }

    @Test
    fun manualSubInIndividualUsesMainForAudioAndReturnsOnMute() {
        val policy = individual(StreamProfile.MAIN, StreamProfile.SUB)
        policy.start()
        assertEquals(StreamProfile.MAIN, policy.effective)

        val manual = policy.requestManual(StreamProfile.SUB)
        assertEquals(PlaybackAction.RESTART, manual.action)
        assertEquals(StreamProfile.SUB, manual.target)
        assertEquals(StreamProfile.SUB, policy.effective)
        assertEquals(StreamProfile.SUB, policy.manualProfile)

        policy.toggleAudio()
        val audioFallback = policy.onTracksChanged(false)
        assertEquals(PlaybackAction.RESTART, audioFallback.action)
        assertEquals(StreamProfile.MAIN, audioFallback.target)
        assertTrue(audioFallback.audioOn)
        assertEquals(StreamProfile.SUB, policy.preferred)
        assertEquals(StreamProfile.MAIN, policy.effective)

        assertTrue(policy.onTracksChanged(true).audioOn)
        val mute = policy.toggleAudio()
        assertEquals(PlaybackAction.RESTART, mute.action)
        assertEquals(StreamProfile.SUB, mute.target)
        assertEquals(StreamProfile.SUB, policy.effective)
    }

    @Test
    fun manualProfileIsTemporaryAndClearedByNewSessionOrMode() {
        val policy = individual(StreamProfile.MAIN, StreamProfile.SUB)
        policy.start()
        policy.requestManual(StreamProfile.SUB)
        assertTrue(policy.start().target == StreamProfile.MAIN)
        assertNull(policy.manualProfile)

        policy.requestManual(StreamProfile.SUB)
        val maximize = policy.setMode(PlaybackMode.GRID)
        assertEquals(PlaybackAction.KEEP, maximize.action)
        assertEquals(StreamProfile.SUB, policy.effective)
        assertNull(policy.manualProfile)
    }

    @Test
    fun manualMainInSingleGridReturnsToSubWhenCleared() {
        val policy = grid(StreamProfile.MAIN, StreamProfile.SUB)
        policy.start()
        assertEquals(StreamProfile.SUB, policy.effective)

        val manual = policy.requestManual(StreamProfile.MAIN)
        assertEquals(PlaybackAction.RESTART, manual.action)
        assertEquals(StreamProfile.MAIN, policy.effective)
        assertTrue(policy.canToggleProfile())

        val cleared = policy.clearManual()
        assertEquals(PlaybackAction.RESTART, cleared.action)
        assertEquals(StreamProfile.SUB, cleared.target)
        assertNull(policy.manualProfile)
    }

    @Test
    fun unavailableManualProfileKeepsTheCurrentPlayback() {
        val policy = individual(StreamProfile.MAIN)
        policy.start()
        val decision = policy.requestManual(StreamProfile.SUB)
        assertEquals(PlaybackAction.KEEP, decision.action)
        assertEquals(StreamProfile.MAIN, policy.effective)
        assertFalse(policy.canToggleProfile())
    }

    @Test
    fun maximizeAndRestoreChangeTheDesiredProfile() {
        val policy = grid(StreamProfile.MAIN, StreamProfile.SUB)
        policy.start()

        val maximize = policy.setMode(PlaybackMode.INDIVIDUAL)
        assertEquals(PlaybackAction.RESTART, maximize.action)
        assertEquals(StreamProfile.MAIN, maximize.target)

        val restore = policy.setMode(PlaybackMode.GRID)
        assertEquals(PlaybackAction.RESTART, restore.action)
        assertEquals(StreamProfile.SUB, restore.target)
    }

    @Test
    fun stableFallbackDoesNotDropActiveAudio() {
        val policy = grid(StreamProfile.MAIN, StreamProfile.SUB)
        policy.start()
        policy.toggleAudio()
        assertEquals(StreamProfile.MAIN, policy.onTracksChanged(false).target)
        assertTrue(policy.onTracksChanged(true).audioOn)

        val stable = policy.onStable(30_000L)
        assertEquals(PlaybackAction.KEEP, stable.action)
        assertEquals(StreamProfile.MAIN, policy.effective)

        val mute = policy.toggleAudio()
        assertEquals(StreamProfile.SUB, mute.target)
        assertEquals(StreamProfile.SUB, policy.effective)
    }

    @Test
    fun audioFallbackDuringRecoveryDoesNotFlapBackImmediately() {
        val policy = grid(StreamProfile.MAIN, StreamProfile.SUB)
        policy.start()
        policy.onFailure(PlaybackFailure.TRANSIENT, 0)
        assertEquals(StreamProfile.MAIN, policy.effective)

        val recovery = policy.onStable(30_000L)
        assertEquals(StreamProfile.SUB, recovery.target)
        policy.toggleAudio()
        assertEquals(StreamProfile.MAIN, policy.onTracksChanged(false).target)

        val failed = policy.onFailure(PlaybackFailure.TRANSIENT, 31_000L)
        assertEquals(PlaybackAction.RETRY, failed.action)
        assertEquals(StreamProfile.MAIN, failed.target)
        assertTrue(failed.audioOn)
    }

    @Test
    fun repeatedFailuresProduceOnlyOneImmediateFallback() {
        val policy = grid(StreamProfile.MAIN, StreamProfile.SUB)
        policy.start()
        val actions = mutableListOf<PlaybackAction>()
        var now = 0L
        repeat(20) {
            actions.add(policy.onFailure(PlaybackFailure.TRANSIENT, now).action)
            now += 1_000L
        }
        assertEquals(1, actions.count { it == PlaybackAction.FALLBACK })
        assertTrue(actions.contains(PlaybackAction.RETRY))
        assertFalse(actions.contains(PlaybackAction.STOP))
    }

    @Test
    fun resumeResetsFallbackToTheModeProfile() {
        val policy = grid(StreamProfile.MAIN, StreamProfile.SUB)
        policy.start()
        policy.onFailure(PlaybackFailure.TRANSIENT, 0)
        assertEquals(StreamProfile.MAIN, policy.effective)

        val resumed = policy.start()
        assertEquals(PlaybackAction.START, resumed.action)
        assertEquals(StreamProfile.SUB, resumed.target)
        assertNull(policy.fallback)
    }

    @Test
    fun noAvailableProfileStopsWithAMessage() {
        val policy = individual()
        val decision = policy.start()
        assertEquals(PlaybackAction.STOP, decision.action)
        assertNull(decision.target)
        assertTrue(decision.message!!.isNotEmpty())
    }

    @Test
    fun profileRecoveryCooldownGrowsAndCaps() {
        assertEquals(300_000L, profileRecoveryCooldownMs(1))
        assertEquals(600_000L, profileRecoveryCooldownMs(2))
        assertEquals(1_200_000L, profileRecoveryCooldownMs(3))
        assertEquals(1_800_000L, profileRecoveryCooldownMs(4))
        assertEquals(1_800_000L, profileRecoveryCooldownMs(99))
        assertEquals(300_000L, profileRecoveryCooldownMs(0))
    }

    @Test
    fun authenticationFailureOnSubStopsWithoutTryingMain() {
        val policy = grid(StreamProfile.MAIN, StreamProfile.SUB)
        policy.start()
        val denied = policy.onFailure(PlaybackFailure.AUTHENTICATION, 0, "401")
        assertEquals(PlaybackAction.STOP, denied.action)
        assertEquals(StreamProfile.SUB, policy.effective)
        assertNull(policy.fallback)
    }

    @Test
    fun twoSlotsKeepIndependentTransportState() {
        val first = grid(StreamProfile.MAIN, StreamProfile.SUB)
        val second = grid(StreamProfile.MAIN, StreamProfile.SUB)
        first.start()
        second.start()
        first.onFailure(PlaybackFailure.TRANSIENT, 0)
        assertEquals(StreamProfile.MAIN, first.effective)
        assertEquals(StreamProfile.SUB, second.effective)
        val secondFailure = second.onFailure(PlaybackFailure.TRANSIENT, 1)
        assertEquals(PlaybackAction.FALLBACK, secondFailure.action)
        assertEquals(StreamProfile.MAIN, second.effective)
    }

    @Test
    fun audioIsOffByDefaultAndMuteKeepsTransportFallbackUntilStableRecovery() {
        val policy = grid(StreamProfile.MAIN, StreamProfile.SUB)
        policy.start()
        assertFalse(policy.audioRequested)
        policy.onFailure(PlaybackFailure.TRANSIENT, 0)
        assertEquals(StreamProfile.MAIN, policy.effective)
        val mute = policy.disableAudio()
        assertEquals(PlaybackAction.KEEP, mute.action)
        assertEquals(StreamProfile.MAIN, policy.effective)
        assertEquals(PlaybackAction.RESTART, policy.onStable(30_000L).action)
        assertEquals(StreamProfile.SUB, policy.effective)
    }

    @Test
    fun gridAudioAttemptWithoutAudioReturnsToSubAfterStable() {
        val policy = grid(StreamProfile.MAIN, StreamProfile.SUB)
        policy.start()
        policy.toggleAudio()
        assertEquals(StreamProfile.MAIN, policy.onTracksChanged(false).target)
        assertEquals(StreamProfile.MAIN, policy.onTracksChanged(false).target)
        assertFalse(policy.audioRequested)
        assertEquals(PlaybackAction.RESTART, policy.onStable(30_000L).action)
        assertEquals(StreamProfile.SUB, policy.effective)
    }

    @Test
    fun individualMuteKeepsSubWhileItIsTheTransportFallback() {
        val policy = individual(StreamProfile.MAIN, StreamProfile.SUB)
        policy.start()
        policy.onFailure(PlaybackFailure.TRANSIENT, 0)
        assertEquals(StreamProfile.SUB, policy.effective)
        assertTrue(policy.toggleAudio().audioOn)
        assertTrue(policy.onTracksChanged(true).audioOn)
        val mute = policy.toggleAudio()
        assertEquals(PlaybackAction.KEEP, mute.action)
        assertEquals(StreamProfile.SUB, policy.effective)
    }

    @Test
    fun retryAfterAlternateFailureProbesTheModeProfileAgain() {
        val policy = grid(StreamProfile.MAIN, StreamProfile.SUB)
        policy.start()
        assertEquals(StreamProfile.MAIN, policy.onFailure(PlaybackFailure.TRANSIENT, 0).target)
        val retry = policy.onFailure(PlaybackFailure.TRANSIENT, 2_000L)
        assertEquals(PlaybackAction.RETRY, retry.action)
        assertEquals(StreamProfile.SUB, retry.target)
    }

    @Test
    fun maximizeAfterAudioFallbackKeepsMainAndMuteDoesNotSwitch() {
        val policy = grid(StreamProfile.MAIN, StreamProfile.SUB)
        policy.start()
        policy.toggleAudio()
        assertEquals(StreamProfile.MAIN, policy.onTracksChanged(false).target)
        assertTrue(policy.onTracksChanged(true).audioOn)

        val maximize = policy.setMode(PlaybackMode.INDIVIDUAL)
        assertEquals(PlaybackAction.KEEP, maximize.action)
        assertEquals(StreamProfile.MAIN, policy.effective)
        assertFalse(policy.audioFallback)

        val mute = policy.toggleAudio()
        assertEquals(PlaybackAction.KEEP, mute.action)
        assertEquals(StreamProfile.MAIN, policy.effective)
    }
}
