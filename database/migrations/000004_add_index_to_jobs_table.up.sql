CREATE INDEX guid_index ON jobs (guid);
CREATE INDEX feed_id_guid_index ON jobs (feed_id, guid);
CREATE INDEX created_at_index ON jobs (created_at);
CREATE INDEX feed_id_published_index ON jobs (feed_id, published);