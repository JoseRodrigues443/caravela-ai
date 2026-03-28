package rag

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"unicode/utf8"
)

const (
	targetRunes   = 900
	overlapRunes  = 120
	minChunkRunes = 80
)

// SplitText splits plain text into overlapping chunks (roughly token-sized for local embedders).
func SplitText(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	if utf8.RuneCountInString(s) <= targetRunes {
		return []string{s}
	}
	var out []string
	rs := []rune(s)
	start := 0
	for start < len(rs) {
		end := start + targetRunes
		if end > len(rs) {
			end = len(rs)
		}
		chunk := strings.TrimSpace(string(rs[start:end]))
		if utf8.RuneCountInString(chunk) >= minChunkRunes || end == len(rs) {
			out = append(out, chunk)
		}
		if end >= len(rs) {
			break
		}
		next := end - overlapRunes
		if next <= start {
			next = start + 1
		}
		start = next
	}
	return out
}

func hashContent(body string) string {
	h := sha256.Sum256([]byte(body))
	return hex.EncodeToString(h[:])
}
