# Weekly plan premortem (Grok Bot routine)

> Every Monday, Grok Bot runs a premortem on the plans you changed last week, and checks the tests you set last time. If nothing changed, it stays silent.

- **For**: anyone who keeps live plans (a launch, a hire, a pricing change) as files and wants them stress-tested before they harden
- **Verified**: not yet (needs one dated run in Grok Bot)
- **Level**: draft
- **Cost**: low (at most 2 plans a run, no sub-agents)

## Why

A premortem is most useful early, and most plans change after the first one. The routine runs it again only when a plan has moved, and keeps the tests from the last run honest: each one has a kill date, and the bot asks you for the result on that date instead of forgetting it.

## Inputs

- The premortem skill, installed at `~/agent-data/workflows/premortem/` (see the repo README for the one-line install)
- A plans folder, `{{plans_folder}}`: one Markdown file per live plan
- A log file, `{{plans_folder}}/premortem-log.md`: the bot writes it, and it is empty on the first run

## Steps

1. **Install the skill**, then create the plans folder and put one plan in it.
2. **Create the routine**: weekly, Monday {{time}}, on a bot you don't use for chat.
3. **Paste the prompt below** as the routine's instruction.
4. **Run it once by hand** and check that the output file and the log look right.
5. **Each Monday**: read the report, reply with the result of any due test, and edit the plan yourself.

## Prompt

```text
You run a weekly premortem routine. Use the premortem skill in ~/agent-data/workflows/premortem/.
Plans: {{plans_folder}}/*.md. Log: {{plans_folder}}/premortem-log.md.

1. Read the log. List the plans changed since the last run date in the log.
   On the first run, take every plan.
2. From the log, list the tests whose kill date is today or earlier and has no result.
3. If steps 1 and 2 are both empty: write one log line "{{date}}: no change", send nothing, stop.
4. For each changed plan (at most 2; pick the most recently changed), run the premortem skill
   with the plan file as the context. Do not use sub-agents: write each failure story
   yourself as a fresh brief, as the skill's no-sub-agent path says.
   Save the full output to ~/agent-data/premortems/{{date}}-<plan-name>.md.
5. Send me one short message:
   - per plan: the most likely failure, the most dangerous failure, and the one test that
     would tell us soonest, with a kill date
   - per due test: ask me for the result. Never guess or fill in a result.
6. Append to the log: the run date, the plans covered, and each new test with its kill date.

Rules:
- Never edit a plan file. Suggest changes; I make them.
- If a plan has more than 2 changed, say which ones you skipped.
- No revenue, customer names or personal details in the message.
```

## Output

Fictional example:

```text
Premortem · 2026-12-14

pricing-change.md
- Most likely: existing customers churn at renewal because the new tier drops a feature they use weekly.
- Most dangerous: the annual-plan discount pulls cash forward and hides the churn for two quarters.
- Test: email the 10 heaviest users of the dropped feature before launch. Kill date 2026-12-28.

Due tests (from 2026-11-30)
- "3 of 5 interviewees name the onboarding step unprompted": what was the result?

Skipped: hiring-plan.md (third changed plan, next week).
```

## Pitfalls

- **Silent weeks matter.** Without the "no change, send nothing" rule, the routine writes a report every week and burns quota on plans that did not move.
- **Invented results.** When a test is due, the bot will guess an outcome from context. The prompt makes it ask; check that it does.
- **Sub-agents in a routine** multiply cost. The skill's no-sub-agent path is enough for a weekly check; run the full version by hand on a big decision.
- **Plan sprawl.** Keep one file per live plan and move finished plans out of the folder, or the routine keeps re-reading them.
- **The bot editing plans.** Give it read access to the plans folder only if your setup allows it; the prompt also forbids edits.

---

Before you share a copy: no keys, tokens or cookies, no revenue figures, no internal paths, no personal details.
