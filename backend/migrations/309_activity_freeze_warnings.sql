-- Only a predefined warning category is shared with the affected member.
-- Keep acknowledgement separate from the immutable administrator review.
ALTER TABLE activity_reviews ADD COLUMN IF NOT EXISTS warning_kind text
    CHECK (warning_kind IS NULL OR (decision='freeze' AND grant_id IS NOT NULL
           AND warning_kind IN ('invite_cluster','shared_source','many_sources')));
ALTER TABLE activity_members ADD COLUMN IF NOT EXISTS last_freeze_read bigint NOT NULL DEFAULT 0;
CREATE INDEX IF NOT EXISTS idx_activity_reviews_grant
    ON activity_reviews (campaign_id,user_id,grant_id,id DESC) WHERE grant_id IS NOT NULL;
