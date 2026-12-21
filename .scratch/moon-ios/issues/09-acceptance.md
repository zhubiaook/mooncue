# Verify the development build on iPhone

Status: resolved

Implementation and simulator checks are recorded in the [verification report](../../../docs/verification/iphone-16.md). Unchecked items still need the full manual or hardware check.
Blocked by: 02, 06, 08

Run the integrated checks and record device, OS, build, results and any limitations. See the [product specification](../spec.md).

## Acceptance checks

- [x] Run Go tests, MyGo vet and race checks where supported. Verify the development build metadata and installation.
- [x] From another app, copy text, open Moon, and run each action in one tap after paste permission. Also test denial and manual input.
- [ ] Exercise offline recovery, locked playback, history restoration, English UI, accessibility labels, dark mode and keyboard layout on a physical iPhone. Separate device observations from simulated results.
