package engine

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Hit is a catalogue name the user can confirm before asking for an exact match.
type Hit struct {
	Name     string `json:"name"`
	Distance int    `json:"distance"`
}

type trigram [3]rune

type searchEntry struct {
	name   string
	text   []rune
	length int
}

// SearchIndex is an immutable index of brand names.
type SearchIndex struct {
	names    []searchEntry
	postings map[trigram][]uint32
}

// NewSearchIndex indexes each distinct case-insensitive catalogue name.
func NewSearchIndex(names []string) *SearchIndex {
	index := &SearchIndex{
		names:    make([]searchEntry, 0, len(names)),
		postings: make(map[trigram][]uint32),
	}
	seen := make(map[string]bool, len(names))
	grams := make(map[trigram]struct{})
	for _, name := range names {
		key := strings.ToLower(name)
		if seen[key] {
			continue
		}
		seen[key] = true
		normalized := normalizeSearch(name)
		if len(normalized) == 0 {
			continue
		}
		id := uint32(len(index.names))
		index.names = append(index.names, searchEntry{name, normalized, utf8.RuneCountInString(name)})
		clear(grams)
		collectTrigrams(normalized, grams)
		for gram := range grams {
			index.postings[gram] = append(index.postings[gram], id)
		}
	}
	return index
}

// Search ranks trigram candidates by the edit distance to the corresponding
// name prefix, then by the full name length. The prefix lets a query omit
// suffixes such as dosage form or packaging.
func (index *SearchIndex) Search(q string, limit int) []Hit {
	results := []Hit{}
	query := normalizeSearch(q)
	if len(query) == 0 || limit <= 0 {
		return results
	}

	grams := make(map[trigram]struct{}, len(query))
	collectTrigrams(query, grams)
	maxDistance := max(1, len(query)/4)
	// A single edit can disrupt up to three query trigrams.
	minShared := len(grams) - 3*maxDistance
	work := make([]int, len(query)+1)
	type rankedHit struct {
		Hit
		length int
	}
	var ranked []rankedHit
	score := func(entry searchEntry) {
		if distance := prefixDistance(query, entry.text, maxDistance, work); distance <= maxDistance {
			ranked = append(ranked, rankedHit{Hit{entry.name, distance}, entry.length})
		}
	}
	if minShared <= 0 {
		for _, entry := range index.names {
			score(entry)
		}
	} else {
		candidates := make(map[uint32]int)
		for gram := range grams {
			for _, id := range index.postings[gram] {
				candidates[id]++
			}
		}
		for id, shared := range candidates {
			if shared >= minShared {
				score(index.names[id])
			}
		}
	}
	slices.SortFunc(ranked, func(a, b rankedHit) int {
		if distance := cmp.Compare(a.Distance, b.Distance); distance != 0 {
			return distance
		}
		if length := cmp.Compare(a.length, b.length); length != 0 {
			return length
		}
		return strings.Compare(a.Name, b.Name)
	})
	for _, hit := range ranked[:min(limit, len(ranked))] {
		results = append(results, hit.Hit)
	}
	return results
}

func normalizeSearch(value string) []rune {
	text := make([]rune, 0, len(value))
	var previous rune
	spaced := false
	for _, char := range value {
		if unicode.IsSpace(char) {
			spaced = len(text) > 0
			continue
		}
		boundary := unicode.IsLetter(previous) && unicode.IsDigit(char) ||
			unicode.IsDigit(previous) && unicode.IsLetter(char)
		if spaced || boundary {
			text = append(text, ' ')
		}
		text = append(text, unicode.ToLower(char))
		previous, spaced = char, false
	}
	return text
}

func collectTrigrams(text []rune, grams map[trigram]struct{}) {
	var a, b rune
	for _, c := range text {
		grams[trigram{a, b, c}] = struct{}{}
		a, b = b, c
	}
}

// Consider every word boundary within the permitted prefix length. Edits may
// insert or remove a space, so the query's word count cannot select a prefix.
func prefixDistance(query, name []rune, limit int, row []int) int {
	for i := range row {
		row[i] = i
	}
	best := limit + 1
	for i, char := range name[:min(len(name), len(query)+limit)] {
		diagonal := row[0]
		row[0] = i + 1
		for j, other := range query {
			cost := 0
			if char != other {
				cost = 1
			}
			above := row[j+1]
			row[j+1] = min(above+1, row[j]+1, diagonal+cost)
			diagonal = above
		}
		if i+1 == len(name) || name[i+1] == ' ' {
			best = min(best, row[len(query)])
			if best == 0 {
				return 0
			}
		}
	}
	return best
}
