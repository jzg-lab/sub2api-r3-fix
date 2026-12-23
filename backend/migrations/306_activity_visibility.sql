-- Visibility is independent of the publication state and schedule.
-- Preserve existing publications. Drafts are always private.
ALTER TABLE activity_campaigns ADD COLUMN hidden BOOLEAN NOT NULL DEFAULT FALSE;
UPDATE activity_campaigns SET hidden = TRUE WHERE state = 'draft';
