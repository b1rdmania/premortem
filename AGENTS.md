# Agent instructions

This repo holds one skill: `skills/premortem/`. The root `SKILL.md` is a link to `skills/premortem/SKILL.md`. Edit only the file in `skills/premortem/`.

## Install request

If a user asks you to install this skill, copy the folder `skills/premortem/` into your skill library. Do not copy the repo root.

| Agent | Destination |
| --- | --- |
| Grok Bot | `~/agent-data/workflows/premortem/` |
| Codex, other Agent Skills hosts | `~/.agents/skills/premortem/` |
| Claude Code | `~/.claude/skills/premortem/` |

Then tell the user the skill is installed, and that they start it with "premortem this" followed by the plan.
