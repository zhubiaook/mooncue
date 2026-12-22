# Unify the app and project under MoonCue

Status: ready-for-agent

Resolution: Implemented and verified.

Apply the [approved name](../spec.md#product-and-project-name) consistently. Preserve the current artwork, layout and user workflows.

## Acceptance checks

- [x] Rename the repository directory to `/opt/code/ios-app/mooncue` without losing Git history or local files. Set the Go module to `mooncue` and update all local imports, including playback.
- [x] Set the MyGo display name to MoonCue and the base identifier to `com.slynxes.mooncue`. Keep version 1.0.0 and background audio. Let MyGo add its development suffix once.
- [x] Update the window title, loading message, voice test and current English documentation. Rename the embedded mark to `resources/mooncue.svg` and repair its references. Keep `resources/icon.png` and the mark visually unchanged.
- [x] Use `mooncue.settings.v1`. Verify fresh credentials, history, favorites and speech cache. Do not migrate, erase or uninstall the previous development app or its data.
- [x] Preserve the independent MoonCLI project, the “Import from MoonCLI” action and its settings format. Distinguish external protocol values from app branding. Keep historical verification records accurate and all relative links valid.
- [x] Audit active project names and identifiers for stale references. Run normal, CGO-disabled and race-enabled Go tests, Go vet and MyGo vet from the renamed directory.
- [x] Run `mygo dev -platform ios -device "iPhone 16"`. Verify MoonCue Dev, `com.slynxes.mooncue.dev`, the installed icon, clean first launch, navigation, settings persistence after relaunch and MoonCLI import using test data. Record the results in English.

## Comments

The user selected MoonCue after a preliminary search for existing app names and approved the new identity without data migration. The search did not establish worldwide exclusivity or trademark availability.

## Verification

- Moved the working tree to `/opt/code/ios-app/mooncue` on the same filesystem. The Git parent remained `7340bb5`. The main package is `mooncue` and the native playback import is `mooncue/modules/playback`.
- Ran `mygo dev -platform ios -device "iPhone 16"` from the new path. The installed Info.plist reports MoonCue Dev, `com.slynxes.mooncue.dev`, version 1.0.0 and audio background mode. The installed app icon matched the previous build byte for byte. The renamed SVG matched the previous vector asset.
- MoonCue Dev had no prior installation on this simulator. It opened with an empty model, no history entries or favorites, and no speech cache. The previous app remained installed with the same data container. No migration ran.
- XCUITest opened History, Ask and Settings. The iOS document picker opened a synthetic MoonCLI settings.json on the simulator. The preview showed the test host with a masked key. After Apply Import, termination and relaunch, the test URL and model were present. No live API was called.
- All 42 Go tests passed in standard, CGO-disabled and race-enabled runs. Go vet and MyGo vet passed. Local Markdown links and anchors were checked.
- The tracker retains its existing feature path so historical issue links remain valid. Historical verification reports describe the names installed at the time. The MoonCLI import label and the speech request's existing `mooncli` user identifier remain unchanged.
- Cleared the synthetic model, URL and key in Settings and verified empty values after another relaunch. Removed the test file. The [simulator Home Screen](../../../docs/verification/mooncue-installed.png) shows the new and earlier apps side by side.
