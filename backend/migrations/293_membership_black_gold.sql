-- Keep the level ID, manual assignments and one-time claim history intact.
-- Upgrade only the original display defaults, preserving customized fields and rates.
UPDATE membership_settings
SET config = jsonb_set(config, '{levels}', (
    SELECT jsonb_agg(
        CASE WHEN item->>'id' = 'diamond' AND item->>'name' = '钻石会员' THEN
            item || '{"name":"黑金会员"}'::jsonb
              || CASE WHEN lower(item->>'color') = '#7551bb' THEN '{"color":"#b89555"}'::jsonb ELSE '{}'::jsonb END
              || CASE WHEN item->>'icon' = 'diamond' THEN '{"icon":"shield"}'::jsonb ELSE '{}'::jsonb END
        ELSE item END ORDER BY ordinal)
    FROM jsonb_array_elements(config->'levels') WITH ORDINALITY AS levels(item, ordinal)
)), revision = revision + 1
WHERE config->'levels' @> '[{"id":"diamond","name":"钻石会员"}]'::jsonb;
