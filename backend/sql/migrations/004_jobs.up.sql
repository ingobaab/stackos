CREATE TABLE jobs (
    id TEXT PRIMARY KEY NOT NULL,
    stack_id TEXT REFERENCES stacks(id) ON DELETE SET NULL,
    type TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'queued',
    progress INTEGER NOT NULL DEFAULT 0,
    phase TEXT,
    message TEXT,
    error TEXT,
    log TEXT NOT NULL DEFAULT '',
    started_at TEXT,
    finished_at TEXT
);

CREATE INDEX idx_jobs_status ON jobs(status);
CREATE INDEX idx_jobs_stack_id ON jobs(stack_id);
