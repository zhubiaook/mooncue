# Implement pronunciation and repeated playback

Status: ready-for-agent
Blocked by: 01, 03

Use Volcengine V3 and MyGo audio for Speak and Look Up. Reuse synthesized audio. See the [product specification](../spec.md).

## Acceptance checks

- [ ] Verify one synthesis for five plays with four one-second gaps, plus 1 and 100 plays, zero interval, invalid inputs, and gain limits.
- [ ] Verify progress, pause, resume, stop, restart and saved preferences. Speak makes no model request.
- [ ] Verify Look Up plays only the source text once by default while the explanation streams. Disabling speech or failing synthesis must preserve the explanation.
