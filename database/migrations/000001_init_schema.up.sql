CREATE TABLE users
(
    id         TEXT PRIMARY KEY,
    created_at INTEGER,
    updated_at INTEGER,
    username   TEXT,
    password   TEXT
);

CREATE TABLE feeds
(
    id         TEXT PRIMARY KEY,
    created_at INTEGER,
    updated_at INTEGER,
    name       TEXT,
    path       TEXT,
    user_id    TEXT
);

CREATE TABLE filters
(
    id            TEXT PRIMARY KEY,
    created_at    INTEGER,
    updated_at    INTEGER,
    feed_id       TEXT,
    name          TEXT,
    and_terms     TEXT,
    or_terms      TEXT,
    exclude_terms TEXT,
    FOREIGN KEY (feed_id) REFERENCES feeds (id) ON DELETE CASCADE
);

-- Table that store jobs reviews
CREATE TABLE jobs
(
    id          INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL,
    created_at  INTEGER,
    updated_at  INTEGER,
    feed_id     TEXT,
    guid        TEXT,
    title       TEXT,
    link        TEXT,
    description TEXT,
    published   INTEGER,
    read        BOOLEAN DEFAULT 0 NOT NULL,
    FOREIGN KEY (feed_id) REFERENCES feeds (id) ON DELETE CASCADE
);

-- As SQLite index content on a virtual table,
-- We need to create a virtual table for hotels_reviews
-- I use the last extension fts5 for full text searching https://www.sqlite.org/fts5.html
-- I use the "porter" tokenizer, check this link for definition: https://www.sqlite.org/fts3.html#tokenizer
CREATE VIRTUAL TABLE jobs_index USING fts5
(
    description,
    tokenize=
    porter
);

-- We need to keep the two table hotels_reviews and hotels reviews_index in sync,
-- as we add or update or delete, trigger can do the trick
-- rowid is a special column on the virtual table that store the unique value of the row, in our example we use the same primary key of hotels_reviews
-- Trigger on CREATE
CREATE TRIGGER after_jobs_insert
    AFTER INSERT
    ON jobs
BEGIN
    INSERT INTO jobs_index (rowid, description)
    VALUES (new.id, new.description);
END;

-- Trigger on UPDATE
CREATE TRIGGER after_jobs_update UPDATE OF description
    ON jobs
BEGIN
    UPDATE jobs_index SET description = new.description WHERE rowid = old.id;
END;

-- Trigger on DELETE
CREATE TRIGGER after_jobs_delete
    AFTER DELETE
    ON jobs
BEGIN
    DELETE FROM jobs_index WHERE rowid = old.id;
END;