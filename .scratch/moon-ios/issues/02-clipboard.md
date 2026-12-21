# Handle automatic paste and manual edits

Status: ready-for-agent
Blocked by: 01

Use MyGo lifecycle and clipboard services on launch and foreground activation. Respect Auto Paste. See the [product specification](../spec.md).

## Acceptance checks

- [ ] Test fresh text, unchanged contents, empty and non-text contents, denied access, and manual Paste.
- [ ] Protect edited drafts and avoid refilling cleared text on repeated activation. Copying a Moon result must not unexpectedly replace its source.
- [ ] Verify zero provider calls before an explicit action. With Auto Paste off, never read automatically.
