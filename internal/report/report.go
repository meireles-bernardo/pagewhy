// Package report writes an investigation as Markdown.
package report

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"pagewhy/internal/alert"
	"pagewhy/internal/diagnose"
	"pagewhy/internal/evidence"
)

// Write prints the answer first and the proof after it.
func Write(w io.Writer, a alert.Alert, d diagnose.Diagnosis, items []evidence.Item, missing []error) error {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s on %s/%s\n\n", a.Name, a.Namespace, a.Pod)
	fmt.Fprintf(&b, "**Likely cause:** %s\n\n%s\n\n**Next step:** %s\n", d.Cause, d.Explanation, d.NextStep)
	if len(missing) > 0 {
		b.WriteString("\n**Not collected:**\n\n")
		for _, err := range missing {
			fmt.Fprintf(&b, "- %s\n", strings.ReplaceAll(err.Error(), "\n", "; "))
		}
	}
	b.WriteString("\n## Evidence\n")
	for _, it := range items {
		mark := ""
		if slices.Contains(d.Evidence, it.ID) {
			mark = " (cited)"
		}
		fmt.Fprintf(&b, "\n### %s%s: %s\n\n", it.ID, mark, it.Source)
		fmt.Fprintf(&b, "Query: `%s`\n\n", it.Query)
		for line := range strings.Lines(it.Content) {
			b.WriteString("    " + line)
		}
		b.WriteByte('\n')
	}
	_, err := io.WriteString(w, b.String())
	return err
}
