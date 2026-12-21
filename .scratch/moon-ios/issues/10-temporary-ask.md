# Separate temporary questions from Home

Status: ready-for-agent

Resolution: Implemented and verified.

Implement the [temporary question flow](../spec.md#temporary-questions) in MyGo Native UI. Use the existing single-turn Ask provider. No legacy data migration is required.

## Acceptance checks

- [x] Launch on Home. Verify Look Up, Translate, Check, and Speak appear in that order. Ask is in the header beside History and Settings and is available with empty input. Question marks never trigger or suggest Ask.
- [x] Tap Ask with a populated Home field and clipboard. Verify a blank focused field, a visible keyboard, and no clipboard read or network request. Paste inserts text without submitting it.
- [x] Send two questions. Verify the second request includes only the second question and replaces the previous answer. Test Copy, Listen, Share, and Clear.
- [x] Switch apps and return while Ask is open. Verify the current text survives and new clipboard contents do not replace it.
- [x] Tap Back during streaming or playback. Verify cancellation, no late updates, unchanged Home text and cached results, and an empty Ask page on reentry.
- [x] With Save History enabled, ask a question and listen to the answer. Verify no Ask entry, favorite, filter, or persisted audio. Repeat with Save History disabled. Check that Home history still respects the preference.
- [x] Run Go tests and MyGo vet, then verify the layout and keyboard on the iPhone 16 simulator.

## Verification

On December 21, 2026, the iPhone 16 simulator running iOS 18.3 passed the XCUITest checks for [Home order](../../../docs/verification/ask-home.png), empty input, [keyboard focus](../../../docs/verification/ask-keyboard.png), Back, and reentry. The development build used the normal provider client.

A separate simulator build used a temporary provider transport with deterministic answers and an MP3 tone. XCUITest exercised consecutive questions, Copy, Paste, Listen, Clear, the system share sheet, app switching, and Back during a delayed request and playback. The share sheet was dismissed without sending anything. With recording enabled, the test history contained only the Home translation. With recording disabled, no history file was created. Neither run persisted answer audio. No live provider credentials were used.

All 25 Go tests passed normally, with CGO disabled, and with the race detector. Go vet and MyGo vet passed.
