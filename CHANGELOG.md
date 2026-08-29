# Changelog

## 1.1.0 — 2026-08-29

Lessons carried over from running the same premortem shape inside a multi-phase research pipeline, where token cost was measured per agent.

- Sub-agents run on `sonnet`, model set explicitly on every spawn. Synthesis stays with the parent.
- Plan context is written once to `premortem-context.md` and read by agents, not pasted into each prompt.
- New assumption-excavator agent: ≥5 unstated assumptions, rated load-bearing and testable.
- Each deep-dive returns a probability/impact rating; "most likely" and "most dangerous" are ranked from returned data.
- Pre-output gate: every failure maps to a revision, every checklist item names its failure, hidden assumption is one unhedged sentence.
- Agents return no preamble or plan recap.
- Softened unverifiable attribution claims; added inline fallback when files can't be written.
- Added LICENSE (MIT, as the README already stated).

## 1.0.0 — 2026-07

Initial release. Six-step Klein-method flow, parallel sub-agent deep-dives, single HTML report.
