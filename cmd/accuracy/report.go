package main

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"slices"
	"strings"
	"time"

	"genericmatch/engine"
)

func readTherapyGroups(input io.Reader) ([]engine.CatalogueRow, map[string]string, error) {
	var catalogue []struct {
		engine.CatalogueRow
		Group string `json:"group"`
	}
	decoder := json.NewDecoder(input)
	if err := decoder.Decode(&catalogue); err != nil {
		return nil, nil, fmt.Errorf("read Jan Aushadhi catalogue: %w", err)
	}
	if catalogue == nil {
		return nil, nil, fmt.Errorf("Jan Aushadhi catalogue must be a JSON array")
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, nil, fmt.Errorf("unexpected content after Jan Aushadhi catalogue")
	}
	rows := make([]engine.CatalogueRow, 0, len(catalogue))
	groups := make(map[string]string, len(catalogue))
	for _, entry := range catalogue {
		rows = append(rows, entry.CatalogueRow)
		code := strings.TrimSpace(entry.DrugCode)
		if _, exists := groups[code]; !exists {
			groups[code] = strings.Join(strings.Fields(entry.Group), " ")
		}
	}
	return rows, groups, nil
}

func therapyGroup(code string, groups map[string]string) string {
	if code == "" {
		return "No expected generic"
	}
	if group := groups[code]; group != "" {
		return group
	}
	return "Unclassified"
}

func (t *totals) add(outcome totals) {
	t.correct += outcome.correct
	t.wrong += outcome.wrong
	t.missed += outcome.missed
	t.unsafe += outcome.unsafe
}

func (t totals) total() int {
	return t.correct + t.wrong + t.missed
}

func (t totals) accuracy() float64 {
	if t.total() == 0 {
		return 0
	}
	return 100 * float64(t.correct) / float64(t.total())
}

func (e evaluation) markdown(now time.Time, label string) string {
	var text strings.Builder
	fmt.Fprintf(&text, "# Catalogue matching accuracy — %s (UTC)\n\n", now.UTC().Format(time.DateOnly))
	fmt.Fprintf(&text, "Evaluation set: %s\n\n", markdownText(label))
	fmt.Fprintf(&text, "| Total brands | Correct | Wrong | Missed | Unsafe | Accuracy |\n")
	fmt.Fprintf(&text, "|---:|---:|---:|---:|---:|---:|\n")
	fmt.Fprintf(&text, "| %d | %d | %d | %d | %d | %.2f%% |\n\n",
		e.total(), e.correct, e.wrong, e.missed, e.unsafe, e.accuracy())
	text.WriteString("## Accuracy by therapy group\n\n")
	text.WriteString("Groups come from the expected generic's catalogue entry, including for wrong and missed decisions. Correct abstentions count toward accuracy. Unsafe matches are included in Wrong and must be zero.\n\n")
	text.WriteString("| Therapy group | Total brands | Correct | Wrong | Missed | Unsafe | Accuracy |\n")
	text.WriteString("|---|---:|---:|---:|---:|---:|---:|\n")
	names := make([]string, 0, len(e.groups))
	for name := range e.groups {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		group := e.groups[name]
		fmt.Fprintf(&text, "| %s | %d | %d | %d | %d | %d | %.2f%% |\n", markdownText(name),
			group.total(), group.correct, group.wrong, group.missed, group.unsafe, group.accuracy())
	}
	return text.String()
}

func markdownText(value string) string {
	return strings.NewReplacer(`\`, `\\`, "|", "&#124;", "`", "&#96;").Replace(html.EscapeString(strings.Join(strings.Fields(value), " ")))
}
