package rag

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"caravela-ai/src/ai"
)

const analysisQuery = `What needs the user's attention across integrations (open reviews, unread threads, recent issues and pull requests)? Focus on actionable items.`

// Chat completes prompts for structured analysis.
type Chat interface {
	Complete(ctx context.Context, req *ai.CompletionRequest) (*ai.CompletionResponse, error)
}

type llmSuggestion struct {
	Title              string            `json:"title"`
	Summary            string            `json:"summary"`
	Severity           string            `json:"severity"`
	Category           string            `json:"category"`
	EvidenceChunkIDs   []int64           `json:"evidence_chunk_ids"`
	EntityRefs         []EntityRef       `json:"entity_refs"`
}

type llmEnvelope struct {
	Suggestions []llmSuggestion `json:"suggestions"`
}

func newSuggestionID() string {
	b := make([]byte, 10)
	_, _ = rand.Read(b)
	return "ais_" + hex.EncodeToString(b)
}

func runAnalysis(ctx context.Context, db *sql.DB, emb Embedder, embedModel string, chat Chat, chatModel string) error {
	if err := RunIncrementalIngest(ctx, db, emb, embedModel); err != nil {
		return err
	}

	qvec, err := emb.Embed(ctx, analysisQuery)
	if err != nil {
		return fmt.Errorf("query embed: %w", err)
	}

	chunks, err := loadChunksWithEmbeddings(db, 4000)
	if err != nil {
		return err
	}
	if len(chunks) == 0 {
		log.Printf("rag analyze: no embedded chunks yet; skipping generation")
		return nil
	}

	type scored struct {
		cr    chunkRecord
		score float64
	}
	scores := make([]scored, 0, len(chunks))
	var skippedDimMismatch int
	for _, c := range chunks {
		if len(c.Embedding) == 0 {
			continue
		}
		if len(qvec) != len(c.Embedding) {
			skippedDimMismatch++
			continue
		}
		s, ok := ScoreRAG(qvec, c.Embedding)
		if !ok {
			continue
		}
		scores = append(scores, scored{c, s})
	}
	if len(scores) == 0 {
		if skippedDimMismatch > 0 {
			log.Printf("rag analyze: no chunks with embeddings matching query dimensions (%d); skipped %d chunks (model mismatch?)", len(qvec), skippedDimMismatch)
		}
		log.Printf("rag analyze: no scored chunks; skipping generation")
		return nil
	}
	sort.Slice(scores, func(i, j int) bool { return scores[i].score > scores[j].score })
	topN := 20
	if len(scores) < topN {
		topN = len(scores)
	}
	topIDs := make(map[int64]chunkRecord)
	var ctxBuilder strings.Builder
	for i := 0; i < topN; i++ {
		c := scores[i].cr
		topIDs[c.ID] = c
		ctxBuilder.WriteString(fmt.Sprintf("--- chunk id=%d table=%s entity=%s score=%.4f\n%s\n", c.ID, c.SourceTable, c.EntityID, scores[i].score, c.Body))
	}

	system := `You are an engineering assistant. Given retrieved context chunks from the user's integrations, produce 0 to 5 concise insight cards.
Return STRICT JSON only, no markdown, matching this schema:
{"suggestions":[{"title":"short title","summary":"2-4 sentences naming specific PR/MR/issue numbers when they appear in the chunks (e.g. #42)","severity":"low|medium|high","category":"review|triage|follow-up|other","evidence_chunk_ids":[numeric ids from context],"entity_refs":[{"table":"notifications|messages|issues|pull_requests|comments","id":"entity uuid"}]}]}
Use only chunk ids that appear in the context. entity_refs must list each pull request or issue the insight is about — use table "pull_requests" or "issues" and the entity id from the chunk header lines (table=... entity=...). Include every distinct PR/MR or issue referenced, not just one.`

	user := "Context chunks:\n" + ctxBuilder.String()

	req := &ai.CompletionRequest{
		Model:       chatModel,
		Messages:    []ai.Message{{Role: "system", Content: system}, {Role: "user", Content: user}},
		Temperature: 0.35,
		MaxTokens:   1800,
		Format:      "json",
	}

	resp, err := chat.Complete(ctx, req)
	if err != nil {
		return fmt.Errorf("analysis completion: %w", err)
	}

	var env llmEnvelope
	if err := json.Unmarshal([]byte(strings.TrimSpace(resp.Content)), &env); err != nil {
		// try to salvage JSON object
		env, err = extractJSONEnvelope(resp.Content)
		if err != nil {
			return fmt.Errorf("parse analysis JSON: %w", err)
		}
	}

	for _, ls := range env.Suggestions {
		if strings.TrimSpace(ls.Title) == "" || strings.TrimSpace(ls.Summary) == "" {
			continue
		}
		evidence := filterEvidence(ls.EvidenceChunkIDs, topIDs)
		refs := ls.EntityRefs
		if len(refs) == 0 {
			refs = inferRefsFromEvidence(topIDs, evidence)
		}
		title := strings.TrimSpace(ls.Title)
		dedup := suggestionDedupKey(title, refs)
		svcTags := serviceTagsFromEvidence(topIDs, evidence)
		sug := &Suggestion{
			ID:               newSuggestionID(),
			Title:            title,
			Summary:          strings.TrimSpace(ls.Summary),
			Severity:         ls.Severity,
			Category:         ls.Category,
			EvidenceChunkIDs: evidence,
			EntityRefs:       refs,
			State:            "active",
			Tags:             svcTags,
			DedupKey:         dedup,
			CreatedAt:        time.Now().UTC(),
		}
		if err := persistSuggestion(db, sug); err != nil {
			log.Printf("rag: persist suggestion: %v", err)
		}
	}
	return nil
}

func filterEvidence(ids []int64, allowed map[int64]chunkRecord) []int64 {
	var out []int64
	for _, id := range ids {
		if _, ok := allowed[id]; ok {
			out = append(out, id)
		}
	}
	return out
}

func inferRefsFromEvidence(topIDs map[int64]chunkRecord, evidence []int64) []EntityRef {
	var refs []EntityRef
	seen := make(map[string]struct{})
	for _, id := range evidence {
		c, ok := topIDs[id]
		if !ok {
			continue
		}
		var meta map[string]string
		_ = json.Unmarshal([]byte(c.MetadataJSON), &meta)
		tbl := meta["source_table"]
		eid := meta["entity_id"]
		if tbl == "" || eid == "" {
			continue
		}
		k := tbl + ":" + eid
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		refs = append(refs, EntityRef{Table: tbl, ID: eid})
		if len(refs) >= 3 {
			break
		}
	}
	return refs
}

// suggestionDedupKey merges recurring insights: same normalized title updates one row.
// Falls back to the first entity ref when the title normalizes to empty.
func suggestionDedupKey(title string, refs []EntityRef) string {
	key := normalizeInsightTitleKey(title)
	if key != "" {
		return "title:" + key
	}
	if len(refs) > 0 {
		return "entity:" + refs[0].Table + ":" + refs[0].ID
	}
	return ""
}

func serviceTagsFromEvidence(topIDs map[int64]chunkRecord, evidence []int64) []string {
	seen := make(map[string]struct{})
	var tags []string
	for _, id := range evidence {
		c, ok := topIDs[id]
		if !ok {
			continue
		}
		var meta map[string]string
		_ = json.Unmarshal([]byte(c.MetadataJSON), &meta)
		src := strings.TrimSpace(meta["source"])
		if src == "" {
			continue
		}
		lk := strings.ToLower(src)
		if _, ok := seen[lk]; ok {
			continue
		}
		seen[lk] = struct{}{}
		tags = append(tags, "svc:"+formatServiceLabel(src))
	}
	return tags
}

func formatServiceLabel(source string) string {
	s := strings.TrimSpace(source)
	if s == "" {
		return ""
	}
	low := strings.ToLower(s)
	switch low {
	case "github":
		return "GitHub"
	case "gitlab":
		return "GitLab"
	case "slack":
		return "Slack"
	case "jira":
		return "Jira"
	case "caravela":
		return "Caravela"
	}
	words := strings.Fields(s)
	for i, w := range words {
		if w == "" {
			continue
		}
		words[i] = strings.ToUpper(w[:1]) + strings.ToLower(w[1:])
	}
	return strings.Join(words, " ")
}

func stripOldServiceTags(tags []string) []string {
	var kept []string
	for _, t := range tags {
		if strings.HasPrefix(t, "svc:") {
			continue
		}
		kept = append(kept, t)
	}
	return kept
}

func extractJSONEnvelope(s string) (llmEnvelope, error) {
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start < 0 || end <= start {
		return llmEnvelope{}, fmt.Errorf("no JSON object in response")
	}
	var env llmEnvelope
	if err := json.Unmarshal([]byte(s[start:end+1]), &env); err != nil {
		return llmEnvelope{}, err
	}
	return env, nil
}
