package services

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/g0tMarks/AI-Interview-Assistant/backend/internal/db"
	"github.com/g0tMarks/AI-Interview-Assistant/backend/internal/extraction"
	"github.com/g0tMarks/AI-Interview-Assistant/backend/internal/storage"
)

const writingSampleSchemaVersion = "writing_sample.v1"

type DocumentIngestionService struct {
	q     *db.Queries
	store storage.Store
}

func NewDocumentIngestionService(q *db.Queries, store storage.Store) *DocumentIngestionService {
	return &DocumentIngestionService{q: q, store: store}
}

type IngestionJobCreateInput struct {
	ClassID           *uuid.UUID
	AssignmentID      *uuid.UUID
	UploaderTeacherID *uuid.UUID
	IdempotencyKey    string
}

type IngestDocumentInput struct {
	IngestionJobID uuid.UUID
	ClassID        *uuid.UUID
	SubmissionID   *uuid.UUID
	UploadKey      string
	Semester       string
	AssignmentName string
	SourceType     string
	IdempotencyKey string
}

type ResolveDocumentInput struct {
	IngestedDocumentID uuid.UUID
	StudentID          uuid.UUID
	TeacherID          *uuid.UUID
}

type CanonicalWritingSample struct {
	Document          CanonicalDocumentMeta      `json:"document"`
	StudentResolution CanonicalStudentResolution `json:"student_resolution"`
	Content           CanonicalContent           `json:"content"`
	Features          CanonicalFeatures          `json:"features"`
	QualityFlags      []string                   `json:"quality_flags"`
	Provenance        CanonicalProvenance        `json:"provenance"`
}

type CanonicalDocumentMeta struct {
	UploadKey      string `json:"upload_key"`
	OriginalName   string `json:"original_name"`
	ContentType    string `json:"content_type"`
	ChecksumSHA256 string `json:"checksum_sha256"`
	PageCount      int    `json:"page_count"`
	IngestedAt     string `json:"ingested_at"`
}

type CanonicalStudentResolution struct {
	ExtractedName string   `json:"extracted_name"`
	Candidates    []string `json:"candidate_student_ids"`
	MatchStrategy string   `json:"match_strategy"`
	Confidence    float64  `json:"confidence"`
	ResolvedUUID  *string  `json:"resolved_uuid,omitempty"`
}

type CanonicalContent struct {
	RawText    string             `json:"raw_text"`
	Paragraphs []string           `json:"paragraphs"`
	Sentences  []string           `json:"sentences"`
	Confidence map[string]float64 `json:"confidence"`
}

type CanonicalFeatures struct {
	SentenceStructure map[string]any `json:"sentence_structure"`
	VocabularyUsage   map[string]any `json:"vocabulary_usage"`
	StylisticMarkers  map[string]any `json:"stylistic_markers"`
	ErrorPatterns     map[string]any `json:"error_patterns"`
	ArgumentStructure map[string]any `json:"argument_structure"`
	QualityScore      float64        `json:"quality_score"`
}

type CanonicalProvenance struct {
	OCRTool                 string `json:"ocr_tool"`
	ParserVersion           string `json:"parser_version"`
	FeatureExtractorVersion string `json:"feature_extractor_version"`
}

func (s *DocumentIngestionService) CreateJob(ctx context.Context, in IngestionJobCreateInput) (db.AppIngestionJob, error) {
	if strings.TrimSpace(in.IdempotencyKey) == "" {
		return db.AppIngestionJob{}, errors.New("idempotencyKey is required")
	}

	params := db.CreateIngestionJobParams{
		IdempotencyKey:    strings.TrimSpace(in.IdempotencyKey),
		ClassID:           toPgUUID(in.ClassID),
		AssignmentID:      toPgUUID(in.AssignmentID),
		UploaderTeacherID: toPgUUID(in.UploaderTeacherID),
	}
	return s.q.CreateIngestionJob(ctx, params)
}

func (s *DocumentIngestionService) ProcessDocument(ctx context.Context, in IngestDocumentInput) (db.AppIngestedDocument, error) {
	if s.store == nil {
		return db.AppIngestedDocument{}, errors.New("storage not configured")
	}
	if strings.TrimSpace(in.UploadKey) == "" {
		return db.AppIngestedDocument{}, errors.New("uploadKey is required")
	}
	if strings.TrimSpace(in.Semester) == "" {
		return db.AppIngestedDocument{}, errors.New("semester is required")
	}
	if in.SourceType == "" {
		in.SourceType = "baseline_supervised"
	}
	if in.IdempotencyKey == "" {
		in.IdempotencyKey = in.UploadKey + ":" + in.Semester + ":" + in.SourceType
	}

	existing, err := s.q.GetIngestedDocumentByIdempotencyKey(ctx, in.IdempotencyKey)
	if err == nil {
		return existing, nil
	}
	if err != pgx.ErrNoRows {
		return db.AppIngestedDocument{}, err
	}

	start := time.Now()
	meta, rc, err := s.store.Open(ctx, in.UploadKey)
	if err != nil {
		return db.AppIngestedDocument{}, err
	}
	defer func() { _ = rc.Close() }()

	bytesData, err := io.ReadAll(rc)
	if err != nil {
		return db.AppIngestedDocument{}, err
	}
	checksum := meta.SHA256
	if checksum == "" {
		sum := sha256.Sum256(bytesData)
		checksum = hex.EncodeToString(sum[:])
	}

	params := db.CreateIngestedDocumentParams{
		IngestionJobID:   pgtype.UUID{Bytes: in.IngestionJobID, Valid: true},
		ClassID:          toPgUUID(in.ClassID),
		SubmissionID:     toPgUUID(in.SubmissionID),
		UploadKey:        in.UploadKey,
		OriginalFilename: pgtype.Text{String: meta.OriginalName, Valid: meta.OriginalName != ""},
		ContentType:      pgtype.Text{String: meta.ContentType, Valid: meta.ContentType != ""},
		ChecksumSha256:   checksum,
		PageCount:        1,
		Status:           "processing",
		SourceType:       toWritingSourceType(in.SourceType),
		Semester:         in.Semester,
		AssignmentName:   pgtype.Text{String: in.AssignmentName, Valid: in.AssignmentName != ""},
		QualityFlags:     []byte("[]"),
		IdempotencyKey:   in.IdempotencyKey,
	}
	doc, err := s.q.CreateIngestedDocument(ctx, params)
	if err != nil {
		return db.AppIngestedDocument{}, err
	}

	text, qualityFlags, err := s.extractTextWithRetry(bytesData, meta.ContentType, meta.OriginalName)
	if err != nil {
		_ = s.q.SetIngestedDocumentStatus(ctx, db.SetIngestedDocumentStatusParams{
			IngestedDocumentID: doc.IngestedDocumentID,
			Status:             "failed",
			FailureReason:      pgtype.Text{String: err.Error(), Valid: true},
		})
		return doc, err
	}

	resolution, studentID := s.resolveStudent(ctx, in.ClassID, text, doc.IngestedDocumentID)
	features := extractFeatureMaps(text)
	if len(qualityFlags) > 0 {
		features.QualityScore = math.Max(0.2, features.QualityScore-0.2)
	}

	canonical := CanonicalWritingSample{
		Document: CanonicalDocumentMeta{
			UploadKey:      in.UploadKey,
			OriginalName:   meta.OriginalName,
			ContentType:    meta.ContentType,
			ChecksumSHA256: checksum,
			PageCount:      1,
			IngestedAt:     time.Now().UTC().Format(time.RFC3339),
		},
		StudentResolution: resolution,
		Content: CanonicalContent{
			RawText:    text,
			Paragraphs: splitParagraphs(text),
			Sentences:  splitSentences(text),
			Confidence: map[string]float64{"ocr": 0.9, "segmentation": 0.95},
		},
		Features: CanonicalFeatures{
			SentenceStructure: features.SentenceStructure,
			VocabularyUsage:   features.VocabularyUsage,
			StylisticMarkers:  features.StylisticMarkers,
			ErrorPatterns:     features.ErrorPatterns,
			ArgumentStructure: features.ArgumentStructure,
			QualityScore:      features.QualityScore,
		},
		QualityFlags: qualityFlags,
		Provenance: CanonicalProvenance{
			OCRTool:                 "internal.extraction",
			ParserVersion:           "v1",
			FeatureExtractorVersion: "v1",
		},
	}

	if err := validateCanonical(canonical); err != nil {
		_ = s.q.SetIngestedDocumentStatus(ctx, db.SetIngestedDocumentStatusParams{
			IngestedDocumentID: doc.IngestedDocumentID,
			Status:             "failed",
			FailureReason:      pgtype.Text{String: "schema validation failed: " + err.Error(), Valid: true},
		})
		return doc, err
	}

	canonicalJSON, _ := json.Marshal(canonical)
	_, err = s.q.UpsertIngestedDocumentJSON(ctx, db.UpsertIngestedDocumentJSONParams{
		IngestedDocumentID: doc.IngestedDocumentID,
		SchemaVersion:      writingSampleSchemaVersion,
		CanonicalJson:      canonicalJSON,
		RenderedMarkdown:   pgtype.Text{String: canonicalToMarkdown(canonical), Valid: true},
	})
	if err != nil {
		return doc, err
	}

	if studentID != nil {
		_, _ = s.q.CreateWritingFeatureVector(ctx, db.CreateWritingFeatureVectorParams{
			IngestedDocumentID: doc.IngestedDocumentID,
			StudentID:          pgtype.UUID{Bytes: *studentID, Valid: true},
			SentenceStructure:  mustJSON(features.SentenceStructure),
			VocabularyUsage:    mustJSON(features.VocabularyUsage),
			StylisticMarkers:   mustJSON(features.StylisticMarkers),
			ErrorPatterns:      mustJSON(features.ErrorPatterns),
			ArgumentStructure:  mustJSON(features.ArgumentStructure),
			QualityScore:       numericFromFloat(features.QualityScore),
			ExplanatoryNotes:   pgtype.Text{String: "Deterministic feature extraction from OCR-normalized text.", Valid: true},
		})
		_, _ = s.q.CreateStudentWritingSample(ctx, db.CreateStudentWritingSampleParams{
			StudentID:         pgtype.UUID{Bytes: *studentID, Valid: true},
			Semester:          in.Semester,
			AssignmentName:    pgtype.Text{String: in.AssignmentName, Valid: in.AssignmentName != ""},
			SourceType:        toWritingSourceType(in.SourceType),
			WrittenAt:         pgtype.Timestamptz{Time: time.Now(), Valid: true},
			TextContent:       text,
			IsTeacherVerified: false,
			RawFeatures:       mustJSON(canonical.Features),
		})
		if in.SubmissionID != nil {
			_, _ = s.q.CreateSubmissionArtifact(ctx, db.CreateSubmissionArtifactParams{
				SubmissionID: pgtype.UUID{Bytes: *in.SubmissionID, Valid: true},
				ArtifactType: "main_text",
				Payload: mustJSON(map[string]any{
					"text":               text,
					"ingestedDocumentId": uuid.UUID(doc.IngestedDocumentID.Bytes).String(),
					"schemaVersion":      writingSampleSchemaVersion,
				}),
				OrderIndex: 0,
			})
		}
		_ = s.q.SetIngestedDocumentStatus(ctx, db.SetIngestedDocumentStatusParams{
			IngestedDocumentID: doc.IngestedDocumentID,
			Status:             "complete",
			FailureReason:      pgtype.Text{},
		})
	} else {
		_ = s.q.SetIngestedDocumentStatus(ctx, db.SetIngestedDocumentStatusParams{
			IngestedDocumentID: doc.IngestedDocumentID,
			Status:             "needs_review",
			FailureReason:      pgtype.Text{},
		})
	}

	_ = start // retained for future stage-timing instrumentation.
	updated, getErr := s.q.GetIngestedDocumentByID(ctx, doc.IngestedDocumentID)
	if getErr == nil {
		return updated, nil
	}
	return doc, nil
}

func (s *DocumentIngestionService) ResolveStudent(ctx context.Context, in ResolveDocumentInput) error {
	doc, err := s.q.GetIngestedDocumentByID(ctx, pgtype.UUID{Bytes: in.IngestedDocumentID, Valid: true})
	if err != nil {
		return err
	}

	if err := s.q.ResolveIngestedDocumentStudent(ctx, db.ResolveIngestedDocumentStudentParams{
		IngestedDocumentID: doc.IngestedDocumentID,
		StudentID:          pgtype.UUID{Bytes: in.StudentID, Valid: true},
		Status:             "linked",
	}); err != nil {
		return err
	}
	if _, err := s.q.CreateStudentIdentityMatch(ctx, db.CreateStudentIdentityMatchParams{
		IngestedDocumentID:  doc.IngestedDocumentID,
		StudentID:           pgtype.UUID{Bytes: in.StudentID, Valid: true},
		MatchStrategy:       "manual_override",
		Confidence:          numericFromFloat(1.0),
		ExtractedName:       pgtype.Text{},
		NormalizedName:      pgtype.Text{},
		IsSelected:          true,
		SelectedByTeacherID: toPgUUID(in.TeacherID),
	}); err != nil {
		return err
	}

	return s.q.SetIngestedDocumentStatus(ctx, db.SetIngestedDocumentStatusParams{
		IngestedDocumentID: doc.IngestedDocumentID,
		Status:             "complete",
		FailureReason:      pgtype.Text{},
	})
}

func (s *DocumentIngestionService) extractTextWithRetry(b []byte, contentType, filename string) (string, []string, error) {
	var lastErr error
	for i := 0; i < 3; i++ {
		text, err := extraction.ExtractText(bytes.NewReader(b), contentType, filename)
		if err == nil {
			flags := []string{}
			if len(text) < 100 {
				flags = append(flags, "very_short_text")
			}
			return text, flags, nil
		}
		lastErr = err
	}
	return "", []string{"ocr_failed"}, lastErr
}

func (s *DocumentIngestionService) resolveStudent(ctx context.Context, classID *uuid.UUID, text string, docID pgtype.UUID) (CanonicalStudentResolution, *uuid.UUID) {
	extracted := extractLikelyName(text)
	normalized := normalizeName(extracted)
	out := CanonicalStudentResolution{
		ExtractedName: extracted,
		MatchStrategy: "none",
		Confidence:    0,
	}
	if classID == nil || extracted == "" {
		return out, nil
	}

	roster, err := s.q.ListRosterByClass(ctx, pgtype.UUID{Bytes: *classID, Valid: true})
	if err != nil {
		return out, nil
	}

	type candidate struct {
		id    uuid.UUID
		name  string
		score float64
	}
	cands := make([]candidate, 0, len(roster))
	for _, r := range roster {
		name := r.StudentDisplayName
		score := nameSimilarity(normalized, normalizeName(name))
		if score > 0.4 {
			cands = append(cands, candidate{id: r.StudentID.Bytes, name: name, score: score})
		}
	}
	sort.Slice(cands, func(i, j int) bool { return cands[i].score > cands[j].score })
	for _, c := range cands {
		out.Candidates = append(out.Candidates, c.id.String())
		_, _ = s.q.CreateStudentIdentityMatch(ctx, db.CreateStudentIdentityMatchParams{
			IngestedDocumentID:  docID,
			StudentID:           pgtype.UUID{Bytes: c.id, Valid: true},
			MatchStrategy:       "roster_name_similarity",
			Confidence:          numericFromFloat(c.score),
			ExtractedName:       pgtype.Text{String: extracted, Valid: extracted != ""},
			NormalizedName:      pgtype.Text{String: normalized, Valid: normalized != ""},
			IsSelected:          false,
			SelectedByTeacherID: pgtype.UUID{},
		})
	}
	if len(cands) == 0 {
		return out, nil
	}

	top := cands[0]
	out.MatchStrategy = "roster_name_similarity"
	out.Confidence = top.score
	if top.score >= 0.86 {
		id := top.id.String()
		out.ResolvedUUID = &id
		_ = s.q.ResolveIngestedDocumentStudent(ctx, db.ResolveIngestedDocumentStudentParams{
			IngestedDocumentID: docID,
			StudentID:          pgtype.UUID{Bytes: top.id, Valid: true},
			Status:             "linked",
		})
		return out, &top.id
	}
	return out, nil
}

type extractedFeatures struct {
	SentenceStructure map[string]any
	VocabularyUsage   map[string]any
	StylisticMarkers  map[string]any
	ErrorPatterns     map[string]any
	ArgumentStructure map[string]any
	QualityScore      float64
}

func extractFeatureMaps(text string) extractedFeatures {
	sentences := splitSentences(text)
	words := tokenizeWords(text)
	paragraphs := splitParagraphs(text)
	avgLen := 0.0
	if len(sentences) > 0 {
		total := 0
		for _, s := range sentences {
			total += len(tokenizeWords(s))
		}
		avgLen = float64(total) / float64(len(sentences))
	}

	uniq := map[string]struct{}{}
	for _, w := range words {
		uniq[w] = struct{}{}
	}
	lex := 0.0
	if len(words) > 0 {
		lex = float64(len(uniq)) / float64(len(words))
	}

	connectiveSet := map[string]bool{"however": true, "therefore": true, "because": true, "although": true, "moreover": true, "thus": true}
	connectives := []string{}
	for _, w := range words {
		if connectiveSet[w] {
			connectives = append(connectives, w)
		}
	}

	punctIssues := 0
	for _, p := range paragraphs {
		p = strings.TrimSpace(p)
		if p != "" && !strings.HasSuffix(p, ".") && !strings.HasSuffix(p, "!") && !strings.HasSuffix(p, "?") {
			punctIssues++
		}
	}

	claimMarkers := countAny(words, []string{"i", "argue", "claim", "believe"})
	evidenceMarkers := countAny(words, []string{"for", "example", "evidence", "data", "according"})
	reasoningMarkers := countAny(words, []string{"because", "therefore", "so", "thus"})

	score := 0.6
	if len(words) > 120 {
		score += 0.2
	}
	if lex > 0.35 {
		score += 0.1
	}
	if punctIssues == 0 {
		score += 0.1
	}
	if score > 1 {
		score = 1
	}

	return extractedFeatures{
		SentenceStructure: map[string]any{
			"avg_sentence_length": avgLen,
			"sentence_count":      len(sentences),
			"punctuation_pattern": map[string]int{"comma_count": strings.Count(text, ","), "semicolon_count": strings.Count(text, ";")},
		},
		VocabularyUsage: map[string]any{
			"type_token_ratio":   lex,
			"token_count":        len(words),
			"unique_token_count": len(uniq),
		},
		StylisticMarkers: map[string]any{
			"connectives":           connectives,
			"first_person_pronouns": countAny(words, []string{"i", "me", "my", "we", "our"}),
		},
		ErrorPatterns: map[string]any{
			"paragraph_terminal_punctuation_issues": punctIssues,
			"double_space_count":                    strings.Count(text, "  "),
		},
		ArgumentStructure: map[string]any{
			"claim_markers":     claimMarkers,
			"evidence_markers":  evidenceMarkers,
			"reasoning_markers": reasoningMarkers,
			"paragraph_count":   len(paragraphs),
		},
		QualityScore: score,
	}
}

func validateCanonical(c CanonicalWritingSample) error {
	if c.Document.ChecksumSHA256 == "" {
		return errors.New("document checksum_sha256 required")
	}
	if strings.TrimSpace(c.Content.RawText) == "" {
		return errors.New("content.raw_text required")
	}
	if len(c.QualityFlags) == 0 {
		c.QualityFlags = []string{}
	}
	return nil
}

func canonicalToMarkdown(c CanonicalWritingSample) string {
	return fmt.Sprintf("# Ingested Sample\n\n- checksum: `%s`\n- extracted name: `%s`\n- quality score: %.2f\n\n## Text\n\n%s\n",
		c.Document.ChecksumSHA256,
		c.StudentResolution.ExtractedName,
		c.Features.QualityScore,
		c.Content.RawText,
	)
}

func extractLikelyName(text string) string {
	reName := regexp.MustCompile(`(?im)^(?:student\s*name|name)\s*[:\-]\s*([a-z][a-z '\-]{2,80})$`)
	if m := reName.FindStringSubmatch(text); len(m) > 1 {
		return strings.TrimSpace(strings.Title(strings.ToLower(m[1])))
	}
	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines) && i < 4; i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) >= 2 && len(parts) <= 4 {
			if unicode.IsUpper([]rune(parts[0])[0]) && unicode.IsUpper([]rune(parts[1])[0]) {
				return line
			}
		}
	}
	return ""
}

func normalizeName(v string) string {
	v = strings.ToLower(v)
	v = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsSpace(r) {
			return r
		}
		return -1
	}, v)
	return strings.Join(strings.Fields(v), " ")
}

func nameSimilarity(a, b string) float64 {
	if a == "" || b == "" {
		return 0
	}
	if a == b {
		return 1
	}
	aw := strings.Fields(a)
	bw := strings.Fields(b)
	if len(aw) == 0 || len(bw) == 0 {
		return 0
	}
	set := map[string]bool{}
	for _, w := range aw {
		set[w] = true
	}
	shared := 0
	for _, w := range bw {
		if set[w] {
			shared++
		}
	}
	return float64(shared*2) / float64(len(aw)+len(bw))
}

func splitParagraphs(text string) []string {
	parts := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n\n")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func splitSentences(text string) []string {
	re := regexp.MustCompile(`[.!?]+\s+`)
	raw := re.Split(strings.TrimSpace(text), -1)
	out := make([]string, 0, len(raw))
	for _, s := range raw {
		s = strings.TrimSpace(s)
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

func tokenizeWords(text string) []string {
	re := regexp.MustCompile(`[a-zA-Z']+`)
	toks := re.FindAllString(strings.ToLower(text), -1)
	return toks
}

func countAny(words []string, needles []string) int {
	set := map[string]bool{}
	for _, n := range needles {
		set[n] = true
	}
	total := 0
	for _, w := range words {
		if set[w] {
			total++
		}
	}
	return total
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

func toPgUUID(v *uuid.UUID) pgtype.UUID {
	if v == nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *v, Valid: true}
}

func toWritingSourceType(v string) db.AppWritingSourceType {
	return db.AppWritingSourceType(v)
}

func numericFromFloat(v float64) pgtype.Numeric {
	var n pgtype.Numeric
	_ = n.Scan(v)
	return n
}
