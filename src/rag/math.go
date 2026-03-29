package rag

import "math"

func cosineSimilarity(a, b []float32) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return -1
	}
	var dot, na, nb float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
		na += float64(a[i]) * float64(a[i])
		nb += float64(b[i]) * float64(b[i])
	}
	if na == 0 || nb == 0 {
		return -1
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

// ScoreRAG returns cosine similarity between query and chunk embeddings.
// ok is false if lengths differ, vectors are empty, or either has zero norm (invalid for ranking).
func ScoreRAG(q, chunk []float32) (score float64, ok bool) {
	if len(q) == 0 || len(chunk) == 0 || len(q) != len(chunk) {
		return 0, false
	}
	var na, nb float64
	for i := range q {
		na += float64(q[i]) * float64(q[i])
		nb += float64(chunk[i]) * float64(chunk[i])
	}
	if na == 0 || nb == 0 {
		return 0, false
	}
	return cosineSimilarity(q, chunk), true
}
