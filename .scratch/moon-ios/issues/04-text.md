# Stream the four text actions

Status: resolved

Implementation and simulator checks are recorded in the [verification report](../../../docs/verification/iphone-16.md). Unchecked items still need the full manual or hardware check.
Blocked by: 01, 03

Adapt the MoonCLI prompts and Anthropic-compatible request behavior in Go. Use independent requests for Ask. See the [product specification](../spec.md).

## Acceptance checks

- [x] Use a mock service to verify both translation directions and 1–3 variants, vocabulary sections and programming examples, and both Check outcomes.
- [x] Verify Ask follows the question language without including earlier messages. Verify progressive rendering before completion.
- [x] Test duplicate taps, Stop, switching actions, stale responses, interrupted streams, partial output and Retry.
