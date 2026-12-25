// Command premortem validates a plan JSON file and renders its
// premortem report as Markdown or JSON. No network, no model.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/b1rdmania/premortem/go"
)

func main() {
	input := flag.String("input", "", "plan JSON file (default: stdin)")
	format := flag.String("format", "md", "output format: md or json")
	example := flag.Bool("example", false, "print an example plan JSON and exit")
	flag.Parse()

	if *example {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(examplePlan()); err != nil {
			fatal(err)
		}
		return
	}

	var data []byte
	var err error
	if *input == "" {
		data, err = io.ReadAll(os.Stdin)
	} else {
		data, err = os.ReadFile(*input)
	}
	if err != nil {
		fatal(err)
	}
	var plan premortem.Plan
	if err := json.Unmarshal(data, &plan); err != nil {
		fatal(fmt.Errorf("parse plan: %w", err))
	}
	if err := plan.Validate(); err != nil {
		fatal(err)
	}
	switch *format {
	case "md":
		fmt.Print(plan.RenderMarkdown())
	case "json":
		out := map[string]any{
			"plan":    plan,
			"ranked":  plan.Ranked(),
			"verdict": plan.Verdict(),
			"gaps":    plan.Gate(5),
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(out); err != nil {
			fatal(err)
		}
	default:
		fatal(fmt.Errorf("unknown format %q: want md or json", *format))
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "premortem:", err)
	os.Exit(1)
}

func examplePlan() premortem.Plan {
	risk := func(title, angle string, p, i int) premortem.Risk {
		return premortem.Risk{
			Title: title, Angle: angle, Probability: p, Impact: i,
			Story:       "Replace with the concrete story of how this killed the plan.",
			Assumption:  "Replace with the assumption that made it possible.",
			EarlySignal: "Replace with an observable signal, threshold and date.",
			Prevention:  "Replace with what is done now.",
			Contingency: "Replace with what happens if the signal appears.",
			Owner:       "Replace with a name.",
		}
	}
	return premortem.Plan{
		Title:            "Example launch",
		Audience:         "Who it is for",
		Success:          "What success looks like, with a number and a date",
		HorizonMonths:    6,
		HiddenAssumption: "The one thing taken for granted",
		CheapTest:        "One test of at most 7 days that could kill the assumption",
		KillCriteria:     []string{"Fewer than N signups by DATE", "Cost per result above X by DATE"},
		Risks: []premortem.Risk{
			risk("Nobody wanted it", "demand", 3, 5),
			risk("Nobody heard of it", "distribution", 4, 4),
			risk("It cost more than it returned", "money", 3, 4),
			risk("It shipped late and broken", "execution", 3, 3),
			risk("A rule changed under it", "competition", 1, 5),
		},
	}
}
