-- Adds the 「Galgame 移植」 section (key galgame-porting) for topics that release
-- a port of a Galgame to another platform.
--
-- Why: ports to Android, Mac and the web became frequent in 2026-11/12 and were
-- filed under development, game-running and galgame-discussion; a user asked
-- for a section of their own (topic 5032).
--
--   * The section joins the technique group, so a topic in it carries the
--     legacy category technique the App reads. It is listed right after
--     game-running; the sections after it move down by one.
--   * game-running and development now point port releases here. Their
--     descriptions are edited only where they still hold the seeded sentence,
--     so a description an admin rewrote is left alone.
--   * No topic is moved here: existing port releases are moved by staff.
--
-- The API from this release on accepts the key: migrate with the deploy.

BEGIN;

UPDATE topic_section SET position = position + 1, updated = CURRENT_TIMESTAMP
WHERE position > (SELECT position FROM topic_section WHERE name = 'game-running')
  AND NOT EXISTS (SELECT 1 FROM topic_section WHERE name = 'galgame-porting');

INSERT INTO topic_section (name, updated, group_id, label, icon, color, position, is_archived, costs_moemoepoint, hidden_from_feeds, description)
SELECT 'galgame-porting', CURRENT_TIMESTAMP, g.id, 'Galgame 移植', 'lucide:monitor-smartphone', 'success',
  (SELECT position + 1 FROM topic_section WHERE name = 'game-running'), false, false, false,
  '发布 Galgame 移植版的分区：把 Galgame 移植到安卓、iOS、Mac、Linux、网页等平台，包括跨引擎移植（如移植到 Ren''Py）、原生重写、模拟器适配包与整合版等。请在标题写明作品名与目标平台，正文说明移植方式、对应的原版与汉化版本、已知问题与反馈渠道。移植后的游戏本体可以上传到友站 LetMoe·一起萌 的对应作品页，上传后鲲 Galgame 论坛的作品页会显示直链下载。寻找或请求移植版请发到「寻求资源」，运行移植版遇到的问题请发到「游戏运行」，移植技术的教程与讨论请发到「开发技术」。'
FROM topic_section_group g
WHERE g.key = 'technique'
  AND NOT EXISTS (SELECT 1 FROM topic_section WHERE name = 'galgame-porting');

UPDATE topic_section
SET description = replace(description, '经验分享与教程同样欢迎。', '经验分享与教程同样欢迎，发布移植版请到「Galgame 移植」。'),
    updated = CURRENT_TIMESTAMP
WHERE name = 'game-running'
  AND description LIKE '%经验分享与教程同样欢迎。%'
  AND description NOT LIKE '%「Galgame 移植」%';

UPDATE topic_section
SET description = replace(description, '只为让某个游戏跑起来的问题请发到「游戏运行」', '发布 Galgame 移植版请到「Galgame 移植」，只为让某个游戏跑起来的问题请发到「游戏运行」'),
    updated = CURRENT_TIMESTAMP
WHERE name = 'development'
  AND description LIKE '%只为让某个游戏跑起来的问题请发到「游戏运行」%'
  AND description NOT LIKE '%「Galgame 移植」%';

COMMIT;
