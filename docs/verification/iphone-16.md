# Moon 1.0.0 on iPhone 16 Simulator

Verified on December 21, 2026 with iOS 18.3, Xcode 27.3, Go 1.27.5 and MyGo 0.11.1. The requested target was the iPhone 16 simulator. The development app installs as Moon Dev with identifier `com.slynxes.moondemo.dev`. The configured base identifier remains `com.slynxes.moondemo`. The installed Info.plist includes audio in UIBackgroundModes.

## Reproduce the build

```sh
go test -count=1 ./...
CGO_ENABLED=0 go test -count=1 ./...
go test -race -count=1 ./...
go vet ./...
go tool mygo vet .
mygo native check modules/playback
mygo dev -platform ios -device "iPhone 16"
```

All 22 Go tests passed in the normal, CGO-disabled and race runs. Both vet checks and the native module check passed. The iOS build compiled the Swift adapter. MyGo supplies playback, UI, sharing, file selection, clipboard text and Keychain. The adapter sets the iOS audio session category and reads the pasteboard change count because the pinned MyGo mobile backend cannot watch changes. The version check avoids repeatedly requesting access to unchanged clipboard contents.

## Simulator observations

Temporary XCUITest runs exercised the app by its English accessibility labels. No provider credentials are bundled. The installed final build uses real HTTP clients and requires personal settings for service requests.

| Tickets | Checks and observations |
| --- | --- |
| 01–02 | Inspected [light](home.png) and [dark](dark.png) layouts at 393 × 852 points. Typed and cleared text. Checked disabled empty actions. Copied from the QA runner, accepted iOS paste access, and verified the source field changed from “reliable” to “resilient” on separate activations. Denying paste still allowed manual input. Manual Paste also worked. |
| 03 | Entered Settings from Home and through Open Settings. Every unconfigured action led to configuration. A separate Keychain test entry persisted a synthetic model across launches. Import parsing, destination checks, independent setup and defaults were exercised by Go tests. |
| 04–05 | A temporary local HTTP transport supplied deterministic text frames and a synthetic MP3 tone to the simulator. Exercised all five actions, [Look Up with fixture data](lookup-test.png), configuration testing, Pause and Resume. A simulated connection failure exposed Retry, which issued another request. Go tests separately used a local TLS server to check streaming, cancellation, request structure, incomplete responses and audio decoding boundaries. |
| 06 | Pressed Home during a sequence of five plays and verified Playback complete on return. In a separate run the simulator display was powered off during playback and XCUITest observed Playback complete. The display was restored. This verifies progress through the sequence, not audible quality or a physical device lock. |
| 07–08 | Switched among actions, restored results, marked a favorite, restarted, filtered favorites, and reopened a Speak record without autoplay. Go tests verified exact request counts, stale callback suppression, rewrites, history deletion and a 100 MB cache limit using a sparse file. |
| 09 | After removing the fixture transport, repeated the foreground paste, five unconfigured actions, settings, history, Clear and Paste checks. The final two consecutive XCUITest runs passed. |

## Remaining device checks

The simulator runs did not use live paid services, a physical iPhone or a real device lock. Verify live response quality and the selected voice with personal credentials. On hardware, listen for exactly five plays and four gaps while locked, interrupt with Stop, and check audio routing. Manually verify file selection from the intended storage provider and the iOS share sheet without sending content to a recipient.
