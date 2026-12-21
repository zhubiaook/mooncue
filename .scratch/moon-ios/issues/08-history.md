# Store local history and manage cached audio

Status: resolved

Implementation and simulator checks are recorded in the [verification report](../../../docs/verification/iphone-16.md). Unchecked items still need the full manual or hardware check.
Blocked by: 07

Add persistent local history, favorites, filters and bounded audio storage. See the [product specification](../spec.md).

## Acceptance checks

- [x] After restart, verify newest-first order, search, action filters, favorites and offline restoration without autoplay.
- [x] Test deletion, clearing and disabling future recording. Unsubmitted drafts and partial results stay out of history.
- [x] Exceed 100 MB with test audio and verify oldest audio is evicted first while text remains available.
