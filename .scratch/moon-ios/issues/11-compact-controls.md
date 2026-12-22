# Compact Home controls and result cards

Status: ready-for-agent

Resolution: Implemented and verified.

Implement the [compact action row](../spec.md#compact-action-row) and [result layout](../spec.md#results-and-shortcuts) with MyGo Native UI. Use the recovered space for results. Preserve one-tap execution, clipboard behavior, and the independent Ask page.

## Acceptance checks

- [x] On Home, show four equal-width 24 pt outline icons in order: open book, opposing arrows, circled checkmark, and speaker with waves. Hide the visible labels. Verify the accessibility names Look Up, Translate, Check, and Speak.
- [x] Measure 48 pt visible faces and 68 pt high touch targets at the original widths. Tap the center and transparent upper and lower margins of each button. Each tap must trigger only that action. Check neighboring controls and scrolling for interference.
- [x] Verify disabled, idle, suggested, and selected styles in light and dark modes. A selected action takes precedence, including after restoring a result. Check that assistive technology can identify the selection.
- [x] Confirm the Home input starts at two lines, expands to six, and scrolls beyond six. Keep Paste and Clear usable with the keyboard open.
- [x] Remove action headings and their reserved space from all four Home result cards and the Answer heading from Ask. Check streaming, completed, and restored results. Preserve Settings and History headings.
- [x] Place the Pronounce speaker beside the Look Up headword. Test short and wrapped phrases, replay, and speech failure. Preserve selectable content and example playback.
- [x] Run Go tests and MyGo vet. On iPhone 16 Simulator, compare before and after using identical short input, lookup result, text size, appearance, and keyboard state. Record the change in visible result height and first body line position separately. The estimated 100–120 pt gain is a hypothesis to measure.

## Verification

Implemented and verified on iPhone 16 Simulator, iOS 18.3. Compare [before](../../../docs/verification/compact-before.png), [after](../../../docs/verification/compact-after.png), and [dark mode](../../../docs/verification/compact-dark.png). The comparison used a separate test build with identical restored “resilient” content, default text size, light appearance, and a closed keyboard. No live service was needed.

| Measurement in points | Before | After | Change |
| --- | ---: | ---: | ---: |
| Short input height | 80 | 55 | −25 |
| Visible button height | 68 | 48 | −20 |
| Touch target width × height | 88.25 × 68 | 88.25 × 68 | Unchanged |
| Top of result viewport | 365 | 320 | −45 |
| Visible result height, ending at y = 804 | 439 | 484 | +45 |
| Top of headword line | 454.5 | 345.2 | −109.3 |
| Top of definition line | 483.8 | 387.0 | −96.8 |

The first line moved farther than the viewport because removing the title and moving Pronounce also freed space inside the card. Measurements use screen coordinates from XCUITest and the 3× screenshots.

- All twelve simulator taps at 3%, 50%, and 97% of target height selected only the expected action. XCUITest identified the four English button names and the selected trait. The suggestion did not set the selected trait.
- With the keyboard open, the input reached 140.9 pt at six lines and remained there at eight. Paste and Clear remained hittable. Long headwords wrapped beside the 44 × 44 pt Pronounce button. Missing speech settings left the definition visible. Scrolling to the end of a long result and tapping Regenerate worked.
- Go tests cover title removal, wrapping, source and example playback routing, first-line Example and Related shortcuts when the headword is missing, and input growth. Normal, CGO-disabled, and race test runs passed, along with Go vet and MyGo vet.
