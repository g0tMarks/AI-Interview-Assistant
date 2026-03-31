package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/g0tMarks/AI-Interview-Assistant/backend/internal/db"
	"github.com/g0tMarks/AI-Interview-Assistant/backend/internal/services"
)

type DocumentIngestionHandler struct {
	q   *db.Queries
	svc *services.DocumentIngestionService
}

func NewDocumentIngestionHandler(q *db.Queries, svc *services.DocumentIngestionService) *DocumentIngestionHandler {
	return &DocumentIngestionHandler{q: q, svc: svc}
}

type CreateIngestionJobRequest struct {
	ClassID           *uuid.UUID `json:"classId"`
	AssignmentID      *uuid.UUID `json:"assignmentId"`
	UploaderTeacherID *uuid.UUID `json:"uploaderTeacherId"`
	IdempotencyKey    string     `json:"idempotencyKey"`
}

func (h *DocumentIngestionHandler) CreateJob(w http.ResponseWriter, r *http.Request) {
	var req CreateIngestionJobRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	job, err := h.svc.CreateJob(r.Context(), services.IngestionJobCreateInput{
		ClassID:           req.ClassID,
		AssignmentID:      req.AssignmentID,
		UploaderTeacherID: req.UploaderTeacherID,
		IdempotencyKey:    req.IdempotencyKey,
	})
	if err != nil {
		http.Error(w, "failed to create ingestion job: "+err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(job)
}

type IngestDocumentRequest struct {
	ClassID        *uuid.UUID `json:"classId"`
	SubmissionID   *uuid.UUID `json:"submissionId"`
	UploadKey      string     `json:"uploadKey"`
	Semester       string     `json:"semester"`
	AssignmentName string     `json:"assignmentName"`
	SourceType     string     `json:"sourceType"`
	IdempotencyKey string     `json:"idempotencyKey"`
}

func (h *DocumentIngestionHandler) IngestDocument(w http.ResponseWriter, r *http.Request) {
	jobID, err := uuid.Parse(chi.URLParam(r, "jobId"))
	if err != nil {
		http.Error(w, "invalid ingestion job id", http.StatusBadRequest)
		return
	}
	var req IngestDocumentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	start := time.Now()
	doc, err := h.svc.ProcessDocument(r.Context(), services.IngestDocumentInput{
		IngestionJobID: jobID,
		ClassID:        req.ClassID,
		SubmissionID:   req.SubmissionID,
		UploadKey:      req.UploadKey,
		Semester:       req.Semester,
		AssignmentName: req.AssignmentName,
		SourceType:     req.SourceType,
		IdempotencyKey: req.IdempotencyKey,
	})
	if err != nil {
		http.Error(w, "failed to ingest document: "+err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"document":           doc,
		"stageDurationMs":    time.Since(start).Milliseconds(),
		"sloTargetUnder5Min": true,
	})
}

func (h *DocumentIngestionHandler) GetJob(w http.ResponseWriter, r *http.Request) {
	jobID, err := uuid.Parse(chi.URLParam(r, "jobId"))
	if err != nil {
		http.Error(w, "invalid ingestion job id", http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	job, err := h.q.GetIngestionJobByID(ctx, pgtype.UUID{Bytes: jobID, Valid: true})
	if err != nil {
		if err == pgx.ErrNoRows {
			http.Error(w, "ingestion job not found", http.StatusNotFound)
			return
		}
		http.Error(w, "failed to get ingestion job", http.StatusInternalServerError)
		return
	}
	docs, err := h.q.ListIngestedDocumentsByJob(ctx, pgtype.UUID{Bytes: jobID, Valid: true})
	if err != nil {
		http.Error(w, "failed to list ingested documents", http.StatusInternalServerError)
		return
	}
	unresolved := 0
	completed := 0
	failed := 0
	for _, d := range docs {
		switch d.Status {
		case "needs_review":
			unresolved++
		case "complete":
			completed++
		case "failed":
			failed++
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"job":       job,
		"documents": docs,
		"metrics": map[string]any{
			"documentsTotal":       len(docs),
			"documentsComplete":    completed,
			"documentsNeedsReview": unresolved,
			"documentsFailed":      failed,
		},
	})
}

type ResolveDocumentRequest struct {
	StudentID uuid.UUID  `json:"studentId"`
	TeacherID *uuid.UUID `json:"teacherId"`
}

func (h *DocumentIngestionHandler) ResolveDocument(w http.ResponseWriter, r *http.Request) {
	docID, err := uuid.Parse(chi.URLParam(r, "documentId"))
	if err != nil {
		http.Error(w, "invalid document id", http.StatusBadRequest)
		return
	}
	var req ResolveDocumentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	if req.StudentID == uuid.Nil {
		http.Error(w, "studentId is required", http.StatusBadRequest)
		return
	}
	if err := h.svc.ResolveStudent(r.Context(), services.ResolveDocumentInput{
		IngestedDocumentID: docID,
		StudentID:          req.StudentID,
		TeacherID:          req.TeacherID,
	}); err != nil {
		http.Error(w, "failed to resolve student for document: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *DocumentIngestionHandler) GetDocument(w http.ResponseWriter, r *http.Request) {
	docID, err := uuid.Parse(chi.URLParam(r, "documentId"))
	if err != nil {
		http.Error(w, "invalid document id", http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	doc, err := h.q.GetIngestedDocumentByID(ctx, pgtype.UUID{Bytes: docID, Valid: true})
	if err != nil {
		if err == pgx.ErrNoRows {
			http.Error(w, "document not found", http.StatusNotFound)
			return
		}
		http.Error(w, "failed to get document", http.StatusInternalServerError)
		return
	}
	jsonDoc, _ := h.q.GetIngestedDocumentJSON(ctx, pgtype.UUID{Bytes: docID, Valid: true})
	matches, _ := h.q.ListIdentityMatchesByDocument(ctx, pgtype.UUID{Bytes: docID, Valid: true})
	featureVector, _ := h.q.GetWritingFeatureVectorByDocument(ctx, pgtype.UUID{Bytes: docID, Valid: true})
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"document":        doc,
		"canonicalJson":   jsonDoc,
		"identityMatches": matches,
		"featureVector":   featureVector,
	})
}
