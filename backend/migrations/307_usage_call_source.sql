-- Only new requests with a trusted public address have a source. Historical
-- ip_address values can contain legacy forwarded headers and must not be used.
ALTER TABLE usage_logs ADD COLUMN IF NOT EXISTS call_source bytea;
