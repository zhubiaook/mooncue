# Implement pronunciation and repeated playback

Status: resolved

Implementation and simulator checks are recorded in the [verification report](../../../docs/verification/iphone-16.md). Unchecked items still need the full manual or hardware check.
Blocked by: 01, 03

Use Volcengine V3 and MyGo audio for Speak and Look Up. Reuse synthesized audio. See the [product specification](../spec.md).

## Acceptance checks

- [x] Verify one synthesis for five plays with four one-second gaps, plus 1 and 100 plays, zero interval, invalid inputs, and gain limits.
- [x] Verify progress, pause, resume, stop, restart and saved preferences. Speak makes no model request.
- [x] Verify Look Up plays only the source text once by default while the explanation streams. Disabling speech or failing synthesis must preserve the explanation.
