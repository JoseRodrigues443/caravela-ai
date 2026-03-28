package rag

import (
	"strings"
	"unicode"
)

// normalizeInsightTitleKey normalizes a title for deduplication (case, punctuation, spacing).
func normalizeInsightTitleKey(title string) string {
	s := strings.TrimSpace(strings.ToLower(title))
	var b strings.Builder
	lastSpace := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			if !lastSpace && b.Len() > 0 {
				b.WriteByte(' ')
				lastSpace = true
			}
			continue
		}
		lastSpace = false
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

// dedupeSuggestionsByTitle keeps the first occurrence per normalized title (callers should order by recency first).
func dedupeSuggestionsByTitle(list []Suggestion) []Suggestion {
	seen := make(map[string]struct{})
	out := make([]Suggestion, 0, len(list))
	for _, s := range list {
		k := normalizeInsightTitleKey(s.Title)
		if k == "" {
			k = s.ID
		}
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		out = append(out, s)
	}
	return out
}
