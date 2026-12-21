# Build the MyGo home screen

Status: resolved

Implementation and simulator checks are recorded in the [verification report](../../../docs/verification/iphone-16.md). Unchecked items still need the full manual or hardware check.

Replace the demo with the English home screen and apply the agreed development build metadata. See the [product specification](../spec.md).

## Acceptance checks

- [x] Verify all five actions and header controls on a narrow iPhone in light and dark mode.
- [ ] Check multiline editing, Clear, keyboard dismissal, scrolling and selection. Empty input cannot submit.
- [x] Confirm a local suggestion changes emphasis only and never sends a request.
