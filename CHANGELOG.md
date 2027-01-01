# Changelog

## Unreleased

## 1.3.0 — 2027-01-01

- Every premortem now ends with one first action: a date, and the result that would change the plan.
- New review mode ("premortem review"): each run logs its predictions to `premortem-log.md`; the review asks what happened and records it.
- Ratings are now compared across all the failures before ranking. Agents rating their own failure alone marked everything high.
- Grok Bot weekly routine: runs a premortem on the plans you changed and asks for the results of due tests (`routines/weekly-premortem.md`, Chinese copy alongside).

## 1.2.0 — 2026-11-28

Runs outside Claude Code. Same method, same output.

- Packaged as a plugin for Claude Code (`.claude-plugin/`) and for Codex and the ChatGPT desktop app (`plugin.json`, `.agents/plugins/marketplace.json`).
- Grok Bot install by URL, with `AGENTS.md` telling the installing agent what to copy.
- The skill moved to `skills/premortem/SKILL.md`. The root `SKILL.md` is a link to it, so existing clone installs keep working.
- Wording no longer assumes Claude: sub-agent model is set explicitly only where the host allows it; workspace scan reads `AGENTS.md` as well as `CLAUDE.md`.
- New fallback for hosts with no sub-agents: each deep-dive is written as a separate pass that does not read the earlier ones.
- Fixed: the deep-dive prompt said "three sections" and listed four.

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
