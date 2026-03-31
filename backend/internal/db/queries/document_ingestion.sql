-- name: CreateIngestionJob :one
INSERT INTO app.ingestion_jobs (
    class_id,
    assignment_id,
    uploader_teacher_id,
    idempotency_key
)
VALUES (
    @class_id::uuid,
    @assignment_id::uuid,
    @uploader_teacher_id::uuid,
    @idempotency_key
)
RETURNING *;

-- name: GetIngestionJobByID :one
SELECT *
FROM app.ingestion_jobs
WHERE ingestion_job_id = @ingestion_job_id::uuid;

-- name: GetIngestedDocumentByIdempotencyKey :one
SELECT *
FROM app.ingested_documents
WHERE idempotency_key = @idempotency_key
LIMIT 1;

-- name: CreateIngestedDocument :one
INSERT INTO app.ingested_documents (
    ingestion_job_id,
    class_id,
    student_id,
    submission_id,
    upload_key,
    original_filename,
    content_type,
    checksum_sha256,
    page_count,
    status,
    source_type,
    semester,
    assignment_name,
    quality_flags,
    idempotency_key
)
VALUES (
    @ingestion_job_id::uuid,
    @class_id::uuid,
    @student_id::uuid,
    @submission_id::uuid,
    @upload_key,
    @original_filename,
    @content_type,
    @checksum_sha256,
    @page_count,
    @status::app.ingestion_status,
    @source_type::app.writing_source_type,
    @semester,
    @assignment_name,
    @quality_flags,
    @idempotency_key
)
RETURNING *;

-- name: GetIngestedDocumentByID :one
SELECT *
FROM app.ingested_documents
WHERE ingested_document_id = @ingested_document_id::uuid;

-- name: ListIngestedDocumentsByJob :many
SELECT *
FROM app.ingested_documents
WHERE ingestion_job_id = @ingestion_job_id::uuid
ORDER BY created_at ASC;

-- name: ListUnresolvedIngestedDocumentsByJob :many
SELECT *
FROM app.ingested_documents
WHERE ingestion_job_id = @ingestion_job_id::uuid
  AND status = 'needs_review'
ORDER BY created_at ASC;

-- name: SetIngestedDocumentStatus :exec
UPDATE app.ingested_documents
SET status = @status::app.ingestion_status,
    failure_reason = @failure_reason,
    updated_at = NOW()
WHERE ingested_document_id = @ingested_document_id::uuid;

-- name: ResolveIngestedDocumentStudent :exec
UPDATE app.ingested_documents
SET student_id = @student_id::uuid,
    status = @status::app.ingestion_status,
    updated_at = NOW()
WHERE ingested_document_id = @ingested_document_id::uuid;

-- name: UpsertIngestedDocumentJSON :one
INSERT INTO app.ingested_document_json (
    ingested_document_id,
    schema_version,
    canonical_json,
    rendered_markdown
)
VALUES (
    @ingested_document_id::uuid,
    @schema_version,
    @canonical_json,
    @rendered_markdown
)
ON CONFLICT (ingested_document_id)
DO UPDATE SET
    schema_version = EXCLUDED.schema_version,
    canonical_json = EXCLUDED.canonical_json,
    rendered_markdown = EXCLUDED.rendered_markdown,
    updated_at = NOW()
RETURNING *;

-- name: GetIngestedDocumentJSON :one
SELECT *
FROM app.ingested_document_json
WHERE ingested_document_id = @ingested_document_id::uuid;

-- name: CreateStudentIdentityMatch :one
INSERT INTO app.student_identity_matches (
    ingested_document_id,
    student_id,
    match_strategy,
    confidence,
    extracted_name,
    normalized_name,
    is_selected,
    selected_by_teacher_id
)
VALUES (
    @ingested_document_id::uuid,
    @student_id::uuid,
    @match_strategy,
    @confidence,
    @extracted_name,
    @normalized_name,
    @is_selected,
    @selected_by_teacher_id::uuid
)
RETURNING *;

-- name: ListIdentityMatchesByDocument :many
SELECT *
FROM app.student_identity_matches
WHERE ingested_document_id = @ingested_document_id::uuid
ORDER BY confidence DESC, created_at ASC;

-- name: CreateWritingFeatureVector :one
INSERT INTO app.writing_feature_vectors (
    ingested_document_id,
    student_id,
    sentence_structure,
    vocabulary_usage,
    stylistic_markers,
    error_patterns,
    argument_structure,
    quality_score,
    explanatory_notes
)
VALUES (
    @ingested_document_id::uuid,
    @student_id::uuid,
    @sentence_structure,
    @vocabulary_usage,
    @stylistic_markers,
    @error_patterns,
    @argument_structure,
    @quality_score,
    @explanatory_notes
)
RETURNING *;

-- name: GetWritingFeatureVectorByDocument :one
SELECT *
FROM app.writing_feature_vectors
WHERE ingested_document_id = @ingested_document_id::uuid;
