# premortem in Go

An optional, deterministic core for the premortem skill, written in Go
with only the standard library. It makes no network calls and needs no
model: the model (or the human) writes the failure stories, and this
package validates the plan, ranks the stories, checks that the biggest
risks carry an early signal, prevention, contingency and owner, and
renders the report. That makes it embeddable in lightweight agents
that cannot afford a heavy runtime.

## Use

```sh
cd go
go run ./cmd/premortem -example > plan.json   # edit plan.json
go run ./cmd/premortem -input plan.json       # Markdown report
go run ./cmd/premortem -input plan.json -format json
go test ./...
```

A plan needs a title, an audience, a measurable success, 5 to 7
failure stories from distinct angles scored 1 to 5 for probability
and impact, a hidden assumption, a cheap test of at most 7 days, and
2 to 4 kill criteria. The gate reports every gap at once instead of
letting a polite review skip them.

Contributed by Lucas Mateo Tabares Franco, who uses the skill with a
lightweight Go agent and wanted the same discipline without a model
call. MIT, same as the rest of the repository.
