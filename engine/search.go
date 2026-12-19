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

	words := 1
	for _, char := range query {
		if char == ' ' {
			words++
		}
	}
	grams := make(map[trigram]struct{}, len(query))
	collectTrigrams(query, grams)
	candidates := make(map[uint32]int)
	for gram := range grams {
		for _, id := range index.postings[gram] {
			candidates[id]++
		}
	}
	maxDistance := max(1, len(query)/4)
	// A single edit can disrupt up to three query trigrams.
	minShared := max(1, len(grams)-3*maxDistance)
	work := make([]int, len(query)+1)
	type rankedHit struct {
		Hit
		length int
	}
	var ranked []rankedHit
	for id, shared := range candidates {
		if shared < minShared {
			continue
		}
		entry := index.names[id]
		prefix := wordPrefix(entry.text, words)
		if len(prefix) > len(query)+maxDistance || len(prefix) < len(query)-maxDistance {
			continue
		}
		if distance := editDistance(query, prefix, work); distance <= maxDistance {
			ranked = append(ranked, rankedHit{Hit{entry.name, distance}, entry.length})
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

func wordPrefix(text []rune, words int) []rune {
	for i, char := range text {
		if char == ' ' {
			words--
			if words == 0 {
				return text[:i]
			}
		}
	}
	return text
}

func editDistance(query, name []rune, row []int) int {
	for i := range row {
		row[i] = i
	}
	for i, char := range name {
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
	}
	return row[len(query)]
}
