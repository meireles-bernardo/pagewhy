// Command pagewhy explains why a Kubernetes alert fired.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"text/tabwriter"
	"time"

	"pagewhy/internal/alert"
	"pagewhy/internal/diagnose"
	"pagewhy/internal/eval"
	"pagewhy/internal/evidence"
	"pagewhy/internal/report"
)

const usage = `usage:
  pagewhy investigate [flags] < alert.json   explain one alert
  pagewhy eval [flags]                       score a diagnoser on the scenarios`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "pagewhy:", err)
		os.Exit(1)
	}
}

// run holds the whole program, away from os.Exit, so that tests can call it.
func run(ctx context.Context, args []string, in io.Reader, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	switch args[0] {
	case "investigate":
		return investigate(ctx, args[1:], in, out)
	case "eval":
		return evaluate(ctx, args[1:], out)
	default:
		return errors.New(usage)
	}
}

func investigate(ctx context.Context, args []string, in io.Reader, out io.Writer) error {
	fs := flag.NewFlagSet("investigate", flag.ContinueOnError)
	kube := fs.String("kube", "http://127.0.0.1:8001", "Kubernetes API address (kubectl proxy)")
	prom := fs.String("prometheus", "", "Prometheus address, empty to skip")
	loki := fs.String("loki", "", "Loki address, empty to skip")
	by := fs.String("by", "rules", "who diagnoses: rules or claude")
	model := fs.String("model", "claude-sonnet-5-6", "model used by -by claude")
	timeout := fs.Duration("timeout", 10*time.Second, "limit for each source")
	if err := fs.Parse(args); err != nil {
		return err
	}
	d, err := diagnoser(*by, *model)
	if err != nil {
		return err
	}
	a, err := alert.Parse(in)
	if err != nil {
		return err
	}

	client := &http.Client{}
	cs := []evidence.Collector{evidence.Kubernetes{BaseURL: *kube, Token: os.Getenv("KUBE_TOKEN"), Client: client}}
	if *prom != "" {
		cs = append(cs, evidence.Prometheus{BaseURL: *prom, Client: client})
	}
	if *loki != "" {
		cs = append(cs, evidence.Loki{BaseURL: *loki, Client: client})
	}
	items, missing := evidence.CollectAll(ctx, a, cs, *timeout)
	if len(items) == 0 {
		return fmt.Errorf("no evidence collected: %w", errors.Join(missing...))
	}

	got, err := d.Diagnose(ctx, a, items)
	if err != nil {
		// The evidence is already useful, so a model outage must not hide it.
		got = diagnose.Diagnosis{Cause: diagnose.Unknown, Explanation: "The diagnosis failed: " + err.Error(), NextStep: "Read the evidence below by hand."}
	}
	return report.Write(out, a, diagnose.Check(got, items), items, missing)
}

func evaluate(ctx context.Context, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("eval", flag.ContinueOnError)
	dir := fs.String("scenarios", "scenarios", "folder with the scenarios")
	by := fs.String("by", "rules", "who diagnoses: rules or claude")
	model := fs.String("model", "claude-sonnet-5-6", "model used by -by claude")
	minCorrect := fs.Int("min-correct", 0, "fail below this number of correct answers")
	if err := fs.Parse(args); err != nil {
		return err
	}
	d, err := diagnoser(*by, *model)
	if err != nil {
		return err
	}
	scenarios, err := eval.Load(*dir)
	if err != nil {
		return err
	}
	results, err := eval.Run(ctx, d, scenarios)
	if err != nil {
		return err
	}
	count := map[eval.Outcome]int{}
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "SCENARIO\tWANT\tGOT\tOUTCOME")
	for _, r := range results {
		count[r.Outcome]++
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", r.Scenario.Name, r.Scenario.Want, r.Got.Cause, r.Outcome)
	}
	if err := w.Flush(); err != nil {
		return err
	}
	fmt.Fprintf(out, "\n%s: %d correct, %d missed, %d wrong, of %d\n",
		d.Name(), count[eval.Correct], count[eval.Missed], count[eval.Wrong], len(results))
	if count[eval.Correct] < *minCorrect {
		return fmt.Errorf("%d correct, need %d", count[eval.Correct], *minCorrect)
	}
	return nil
}

func diagnoser(by, model string) (diagnose.Diagnoser, error) {
	switch by {
	case "rules":
		return diagnose.Rules{}, nil
	case "claude":
		key := os.Getenv("ANTHROPIC_API_KEY")
		if key == "" {
			return nil, errors.New("-by claude needs ANTHROPIC_API_KEY")
		}
		return diagnose.Claude{APIKey: key, Model: model, BaseURL: "https://api.anthropic.com", Client: &http.Client{Timeout: 2 * time.Minute}}, nil
	default:
		return nil, fmt.Errorf("unknown diagnoser %q", by)
	}
}
