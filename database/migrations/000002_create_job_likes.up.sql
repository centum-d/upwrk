CREATE TABLE job_likes
(
    id         TEXT PRIMARY KEY,
    created_at INTEGER,
    updated_at INTEGER,
    job_id     TEXT,
    user_id    TEXT,
    FOREIGN KEY (job_id) REFERENCES jobs (id) ON DELETE CASCADE
);