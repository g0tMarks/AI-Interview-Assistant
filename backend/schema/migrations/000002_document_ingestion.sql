CREATE TYPE app.ingestion_status AS ENUM (
    'uploaded',
    'processing',
    'needs_review',
    'linked',
    'analyzed',
    'complete',
    'failed'
);

CREATE TABLE app.ingestion_jobs (
    ingestion_job_id      UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    class_id              UUID REFERENCES app.classes(class_id) ON DELETE SET NULL,
    assignment_id         UUID REFERENCES app.submissions(submission_id) ON DELETE SET NULL,
    uploader_teacher_id   UUID REFERENCES app.teachers(teacher_id) ON DELETE SET NULL,
    idempotency_key       TEXT NOT NULL,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (idempotency_key)
);

CREATE TABLE app.ingested_documents (
    ingested_document_id  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    ingestion_job_id      UUID NOT NULL REFERENCES app.ingestion_jobs(ingestion_job_id) ON DELETE CASCADE,
    class_id              UUID REFERENCES app.classes(class_id) ON DELETE SET NULL,
    student_id            UUID REFERENCES app.students(student_id) ON DELETE SET NULL,
    submission_id         UUID REFERENCES app.submissions(submission_id) ON DELETE SET NULL,
    upload_key            TEXT NOT NULL,
    original_filename     TEXT,
    content_type          TEXT,
    checksum_sha256       TEXT NOT NULL,
    page_count            INT NOT NULL DEFAULT 1,
    status                app.ingestion_status NOT NULL DEFAULT 'uploaded',
    source_type           app.writing_source_type NOT NULL,
    semester              TEXT NOT NULL,
    assignment_name       TEXT,
    quality_flags         JSONB NOT NULL DEFAULT '[]'::jsonb,
    failure_reason        TEXT,
    idempotency_key       TEXT NOT NULL,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (idempotency_key)
);

CREATE TABLE app.ingested_document_json (
    ingested_document_id  UUID PRIMARY KEY REFERENCES app.ingested_documents(ingested_document_id) ON DELETE CASCADE,
    schema_version        TEXT NOT NULL,
    canonical_json        JSONB NOT NULL,
    rendered_markdown     TEXT,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE app.student_identity_matches (
    student_identity_match_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    ingested_document_id      UUID NOT NULL REFERENCES app.ingested_documents(ingested_document_id) ON DELETE CASCADE,
    student_id                UUID NOT NULL REFERENCES app.students(student_id) ON DELETE CASCADE,
    match_strategy            TEXT NOT NULL,
    confidence                NUMERIC(5,4) NOT NULL,
    extracted_name            TEXT,
    normalized_name           TEXT,
    is_selected               BOOLEAN NOT NULL DEFAULT FALSE,
    selected_by_teacher_id    UUID REFERENCES app.teachers(teacher_id) ON DELETE SET NULL,
    created_at                TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE app.writing_feature_vectors (
    writing_feature_vector_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    ingested_document_id      UUID NOT NULL UNIQUE REFERENCES app.ingested_documents(ingested_document_id) ON DELETE CASCADE,
    student_id                UUID REFERENCES app.students(student_id) ON DELETE SET NULL,
    sentence_structure        JSONB NOT NULL DEFAULT '{}'::jsonb,
    vocabulary_usage          JSONB NOT NULL DEFAULT '{}'::jsonb,
    stylistic_markers         JSONB NOT NULL DEFAULT '{}'::jsonb,
    error_patterns            JSONB NOT NULL DEFAULT '{}'::jsonb,
    argument_structure        JSONB NOT NULL DEFAULT '{}'::jsonb,
    quality_score             NUMERIC(5,4) NOT NULL DEFAULT 0,
    explanatory_notes         TEXT,
    created_at                TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ingested_documents_job_status
    ON app.ingested_documents(ingestion_job_id, status);

CREATE INDEX IF NOT EXISTS idx_ingested_documents_student
    ON app.ingested_documents(student_id);

CREATE INDEX IF NOT EXISTS idx_ingested_documents_checksum
    ON app.ingested_documents(checksum_sha256);

CREATE INDEX IF NOT EXISTS idx_identity_matches_document
    ON app.student_identity_matches(ingested_document_id, confidence DESC);

CREATE INDEX IF NOT EXISTS idx_feature_vectors_student
    ON app.writing_feature_vectors(student_id, created_at DESC);
