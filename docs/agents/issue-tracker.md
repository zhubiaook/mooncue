# Local Markdown issue tracker

Use one directory per feature under `.scratch/<feature-slug>/`.

- Save the spec as `spec.md`.
- Save each implementation ticket separately as `issues/NN-<slug>.md`, starting at `01`.
- Put a `Status:` line near the top using a label from `triage-labels.md`.
- Append discussion under `## Comments`.

To publish, create the directory and file as needed. To fetch a ticket,
read the supplied path or find its number within the feature.

## Wayfinder

Keep notes, decisions, and open questions in `.scratch/<effort>/map.md`.
Store each question in `issues/NN-<slug>.md` under that effort.
Set `Type:` to `research`, `prototype`, `grilling`, or `task`.
List dependencies on a `Blocked by: NN, NN` line.

Choose the lowest-numbered open, unclaimed ticket whose dependencies
are all resolved. Save `Status: claimed` before starting work.
Append the result under `## Answer`, set `Status: resolved`, and add
a summary and link under `## Decisions so far` in `map.md`.
