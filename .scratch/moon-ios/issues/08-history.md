# Store local history and manage cached audio

Status: ready-for-agent
Blocked by: 07

Add persistent local history, favorites, filters and bounded audio storage. See the [product specification](../spec.md).

## Acceptance checks

- [ ] After restart, verify newest-first order, search, action filters, favorites and offline restoration without autoplay.
- [ ] Test deletion, clearing and disabling future recording. Unsubmitted drafts and partial results stay out of history.
- [ ] Exceed 100 MB with test audio and verify oldest audio is evicted first while text remains available.
