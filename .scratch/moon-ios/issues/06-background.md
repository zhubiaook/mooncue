# Continue playback while locked

Status: ready-for-agent
Blocked by: 05

Apply ADR 0003. Keep any native code confined to the verified MyGo capability gap. See the [product specification](../spec.md).

## Acceptance checks

- [ ] Build with background audio enabled. On iPhone, switch apps and lock during a repeated sequence. Verify all plays and gaps complete without duplicates.
- [ ] Verify stopping ends playback, foregrounding restores progress, and playback does not initiate new actions.
