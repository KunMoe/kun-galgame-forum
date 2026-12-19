-- Removes galgame-porting. Its topics, drafts, requests, classifications and
-- archived relations go to development, which shares its legacy category, so
-- topic.category does not change.

BEGIN;

UPDATE user_purge_archive a
SET row_data = jsonb_set(a.row_data, '{topic_section_id}', to_jsonb(d.id)),
    row_pk = CASE WHEN a.row_pk ? 'topic_section_id' THEN jsonb_set(a.row_pk, '{topic_section_id}', to_jsonb(d.id)) ELSE a.row_pk END
FROM topic_section p, topic_section d
WHERE a.table_name = 'topic_section_relation'
  AND p.name = 'galgame-porting' AND d.name = 'development'
  AND (a.row_data ->> 'topic_section_id')::int = p.id;

UPDATE topic_section_relation r SET topic_section_id = d.id, updated = CURRENT_TIMESTAMP
FROM topic_section p, topic_section d
WHERE p.name = 'galgame-porting' AND d.name = 'development' AND r.topic_section_id = p.id;

UPDATE topic_draft SET sections = '["development"]'
WHERE sections <> '' AND sections::jsonb ->> 0 = 'galgame-porting';

UPDATE topic_section_request SET from_section = 'development' WHERE from_section = 'galgame-porting';
UPDATE topic_section_request SET to_section = 'development' WHERE to_section = 'galgame-porting';
UPDATE topic_classification SET section = 'development' WHERE section = 'galgame-porting';

UPDATE topic_section
SET description = replace(description, '经验分享与教程同样欢迎，发布移植版请到「Galgame 移植」。', '经验分享与教程同样欢迎。')
WHERE name = 'game-running';

UPDATE topic_section
SET description = replace(description, '发布 Galgame 移植版请到「Galgame 移植」，', '')
WHERE name = 'development';

UPDATE topic_section SET position = position - 1
WHERE position > (SELECT position FROM topic_section WHERE name = 'galgame-porting');

DELETE FROM topic_section WHERE name = 'galgame-porting';

COMMIT;
