CREATE INDEX CONCURRENTLY IF NOT EXISTS api_keys_team_member ON api_keys(team_member_id,id) WHERE team_member_id IS NOT NULL;
