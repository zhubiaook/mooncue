# Create the Moon icon and expand reading space

Status: ready-for-agent

Resolution: Implemented and verified.

Implement the [Moon identity and compact header](../spec.md#mooncue-identity-and-compact-header) and [bottom scrolling](../spec.md#bottom-scrolling) with MyGo Native UI.

## Acceptance checks

- [x] Deliver one original crescent and speech bubble mark in two treatments. Verify the opaque 1024 × 1024 white-on-gradient app icon in the installed iPhone Home Screen and the transparent monochrome 24–26 pt mark in the app. Check small-size legibility and both appearances.
- [x] Replace the visible Moon title on Home. Verify the mark is inert and the header stays clear of the status area. Check the three borderless outline buttons in order, their English accessibility names, pressed feedback, separate 44 × 44 pt or larger targets and one-tap navigation.
- [x] Keep the source field, Paste, Clear and the four Home actions usable at their existing sizes. Retain the Ask, History and Settings page headings and navigation.
- [x] Exercise short and long results on Home and Ask, a long History list and the Settings form. Verify content scrolls under the home indicator with no fixed outer bottom strip. Scroll to the end and tap the final controls, including Regenerate, clear of the gesture area.
- [x] Open and dismiss the keyboard on each applicable page. Verify the last item can scroll above it and the viewport recovers when it closes. Test a narrow layout and both appearances.
- [x] Run Go tests, race checks, Go vet and MyGo vet. Launch with `mygo dev -platform ios -device "iPhone 16"`. Record comparable before and after screenshots and measurements.

## Measurement

Use the same long Look Up result, input height, appearance, text size and keyboard state. Record the result viewport's top and bottom coordinates, visible height during scrolling and clearance below the final control at rest. Compare the header and bottom changes separately.

The estimated header saving is 12–20 pt. Removing the 14 pt bottom margin on a device with a 34 pt bottom inset could extend the scrolling viewport by 48 pt. Treat the combined 60–68 pt as an estimate to verify. The portion behind the home indicator does not count as safe space for stationary controls.

## Verification

Compared [before](../../../docs/verification/space-before.png), [after](../../../docs/verification/space-after.png) and [dark mode](../../../docs/verification/space-dark.png) on iPhone 16 Simulator, iOS 18.3. The isolated build restored the same long “resilient” result with a two-line input, default text size and a closed keyboard. No provider requests were needed. Measurements use XCUITest frames and 3× screenshots on a 393 × 852 pt display.

| Measurement in points | Before | After |
| --- | ---: | ---: |
| Result top | 320 | 308 |
| Scrolling bottom | 804 | 852 |
| Scrolling height | 484 | 544 |
| Height above the gesture inset | 484 | 510 |
| Regenerate lower edge at rest | 790 | 798 |
| Clearance above safe bottom at y = 818 | 28 | 20 |

The header saved 12 pt. Extending scrolling by 48 pt added 60 pt overall, including 34 pt under the gesture indicator. At rest, the last card retains a 6 pt trailing gap and 14 pt internal padding. Regenerate remains tappable. The header controls measure 44 × 44 pt and the four Home actions remain 88.25 × 68 pt each.

Go UI tests cover 320 and 393 pt widths, touch feedback, navigation and inset changes on all four pages. The normal, CGO-disabled and race-enabled test suites passed along with Go vet and MyGo vet.

With the keyboard open, the visible edge above the suggestion bar was y = 516. XCUITest measured the bottom of Regenerate at y = 496 on Home and Ask, Clear History at y = 510 and the last Settings label at y = 496. The isolated test exercised Clear History and cancelled the confirmation. It changed the Save History draft without saving it.

The [vector mark](../../../resources/mooncue.svg) supplies the header silhouette. The [app icon](../../../resources/icon.png) uses the same path in white, scaled by 0.78 and translated by (11, 10) in a 100-unit square. Its linear gradient runs from (12%, 0%) to (85%, 100%) with stops #2696FF at 0%, #275BF1 at 52% and #4130C8 at 100%.

The normal development build passed the Home and Ask regression. The [installed Moon Dev icon](../../../docs/verification/space-installed.png) displayed the new mark on the simulator Home Screen.

The narrow-width Home and Ask regression samples the rendered card padding in both appearances. A short card ends below its controls without filling the viewport. A long card reaches the last screen pixel under the gesture inset.
