# Configure providers independently

Status: ready-for-agent
Blocked by: 01

Build Settings, Keychain storage, manual entry, connection tests and import as described in the spec. See the [product specification](../spec.md).

## Acceptance checks

- [ ] Exercise text-only, speech-only and complete settings with synthetic fixtures. Verify Keychain persistence across restart.
- [ ] Preview hosts before applying. Verify malformed input, canceled imports and changed hosts cannot leak or misroute credentials.
- [ ] Verify first launch reaches Home and missing configuration offers Open Settings without losing input.
