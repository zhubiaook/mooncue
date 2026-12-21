# Configure providers independently

Status: resolved

Implementation and simulator checks are recorded in the [verification report](../../../docs/verification/iphone-16.md). Unchecked items still need the full manual or hardware check.
Blocked by: 01

Build Settings, Keychain storage, manual entry, connection tests and import as described in the spec. See the [product specification](../spec.md).

## Acceptance checks

- [x] Exercise text-only, speech-only and complete settings with synthetic fixtures. Verify Keychain persistence across restart.
- [ ] Preview hosts before applying. Verify malformed input, canceled imports and changed hosts cannot leak or misroute credentials.
- [x] Verify first launch reaches Home and missing configuration offers Open Settings without losing input.
