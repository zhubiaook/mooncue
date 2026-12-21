# Implement result shortcuts and reuse

Status: resolved

Implementation and simulator checks are recorded in the [verification report](../../../docs/verification/iphone-16.md). Unchecked items still need the full manual or hardware check.
Blocked by: 04, 05

Implement the action-specific shortcuts in the spec and cache completed results for unchanged source text. See the [product specification](../spec.md).

## Acceptance checks

- [x] Run Translate, Check, Speak, then Translate on the same input. Confirm only one translation request. Regenerate must issue a new request.
- [ ] Verify each shortcut targets the selected translation, example, related word, rewrite or answer. Verify sharing uses the intended text.
- [x] Verify replacement or editing invalidates stale results and prevents old callbacks from changing the new view.
