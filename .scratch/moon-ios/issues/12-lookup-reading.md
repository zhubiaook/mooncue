# Improve Look Up reading and playback

Status: ready-for-agent

Resolution: Implemented and verified.

Follow the [reading layout](../spec.md#reading-a-vocabulary-explanation), [result icons](../spec.md#result-icons) and [playback rules](../spec.md#pronunciation-and-playback). Prefer MyGo Native UI.

## Acceptance checks

- [x] Delay the first Look Up token. Show the source and speaker immediately. Cancel automatic pronunciation before text arrives. Verify the query continues, audio stays stopped and the completed header shows the headword once with IPA and part of speech. Also let audio continue across streaming updates without restarting.
- [x] Verify manual playback with Auto Pronunciation off and silent cache and history restores.
- [x] Set both playback counts above one. Confirm Translate, Check and Ask each play once, support in-place cancellation and never show the audio toolbar. Confirm Speak retains its independent count, progress, pause, resume, restart and stop controls.
- [x] On all four reading pages, compare the same scrolled result before, during and after loading, playing, switching, cancelling, finishing and failing. Verify unchanged text coordinates and scroll position. Check the missing-voice Settings shortcut.
- [x] Test automatic and manual pronunciation and examples at counts 1, 3 and 100. Cancel during preparation and between repetitions. Switch quickly between identical examples. Ignore stale callbacks. Preserve Speak controls.
- [x] Verify grouped numbered senses, variable example counts, long phrases, Memory Tip and Related in fresh, cached and restored results. Keep malformed and partial responses readable without data loss.
- [x] Verify inline and wrapped example controls, 44 pt targets, English accessibility labels, Copy feedback, clipboard protection and Ask privacy. Check both appearances on iPhone 16 Simulator.
- [x] Run Go tests, race checks, Go vet and MyGo vet. Record simulator evidence and identify any simulated services.

## Comments

The user confirmed immediate access to the speaker during streaming and the same play/cancel interaction across reading pages. All Look Up speakers retain the existing 1–100 play setting, including examples.

## Verification

- iPhone 16 Simulator, iOS 18.3, MyGo v0.11.1. See [light](../../../docs/verification/reading-light.png) and [dark](../../../docs/verification/reading-dark.png) results. A separate temporary build supplied delayed text and a local MP3 through simulated HTTP responses. Playback used the app's decoder and player with gain set to zero. No live service or physical device was tested.
- XCUITest cancelled Pronounce before the first text response. The explanation arrived with one header and no restarted audio. A separate run kept automatic playback active through completion. Switching between duplicate examples selected only the tapped speaker.
- XCUITest measured 44 × 44 pt targets and unchanged speaker frames during playback, cancellation and completion, including after scrolling Look Up. Go UI tests checked all four scrolled reading views through preparation, playback, cancellation and missing settings. A malformed audio response displayed a retry overlay.
- Temporary playback logging confirmed counts of 1, 3 and 100 for automatic and manual pronunciation and examples. The 100-play sequences were interrupted after several plays to verify cancellation. The Go repeat test exercised all 100. With automatic pronunciation disabled, both manual controls still played three times. Cached and restored results stayed silent.
- Translate, Check and Ask supported cancellation and completed one play with both counts set to three. Speak retained pause, resume, restart and stop. Copy briefly showed a checkmark without moving controls. The simulator pasteboard contained only “She is resilient.”
- Normal, CGO-disabled and race-enabled Go tests, Go vet and MyGo vet passed.
- The normal development build passed a separate iPhone 16 Simulator regression for Home targets and Ask navigation and input.
- After review, regression tests covered interrupted lookups, introductory lines and bracketed IPA. The full Go suite and both simulator builds passed again. Copy feedback now depends on a successful clipboard write.
