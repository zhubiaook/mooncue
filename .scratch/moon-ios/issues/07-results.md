# Implement result shortcuts and reuse

Status: ready-for-agent
Blocked by: 04, 05

Implement the action-specific shortcuts in the spec and cache completed results for unchanged source text. See the [product specification](../spec.md).

## Acceptance checks

- [ ] Run Translate, Check, Speak, then Translate on the same input. Confirm only one translation request. Regenerate must issue a new request.
- [ ] Verify each shortcut targets the selected translation, example, related word, rewrite or answer. Verify sharing uses the intended text.
- [ ] Verify replacement or editing invalidates stale results and prevents old callbacks from changing the new view.
