-- Database kun_galgame_infra. One JSON object per line for every account that
-- passes the gate: registered for more than 90 days and holding more than 100
-- moemoepoint. The command then drops those with no year to look back on.
WITH w AS (
  SELECT :'since'::timestamptz AS since, :'until'::timestamptz AS until, now() AS at
), member AS (
  SELECT u.id, u.created_at
  FROM users u, w
  WHERE u.status = 0 AND u.anonymized_at IS NULL AND u.deleted_at IS NULL
    AND u.created_at < w.at - interval '90 days' AND u.moemoepoint > 100
), checkin AS (
  SELECT DISTINCT a.user_id, (t.created_at AT TIME ZONE 'Asia/Shanghai')::date AS day
  FROM ledger_transfers t
  JOIN ledger_entries e ON e.transfer_id = t.id
  JOIN ledger_accounts a ON a.id = e.account_id
  JOIN member m ON m.id = a.user_id, w
  WHERE t.reason = 'daily_checkin' AND t.source_app = '4ed9bc99ec0a789a4796b83e22bd84c5'
    AND t.created_at >= w.since AND t.created_at < w.until
), streak AS (
  SELECT user_id, count(*) AS days
  FROM (SELECT user_id, day - (row_number() OVER (PARTITION BY user_id ORDER BY day))::int AS run FROM checkin) r
  GROUP BY user_id, run
), checkins AS (
  SELECT c.user_id, c.days, s.longest
  FROM (SELECT user_id, count(*) AS days FROM checkin GROUP BY user_id) c
  JOIN (SELECT user_id, max(days) AS longest FROM streak GROUP BY user_id) s USING (user_id)
), moyu_checkin AS (
  SELECT a.user_id, count(*) AS days
  FROM ledger_transfers t
  JOIN ledger_entries e ON e.transfer_id = t.id
  JOIN ledger_accounts a ON a.id = e.account_id
  JOIN member m ON m.id = a.user_id, w
  WHERE t.reason = 'daily_checkin' AND t.source_app = 'df3ff6008d740bfacbe46aa8cf483cf2'
    AND t.created_at >= w.since AND t.created_at < w.until
  GROUP BY a.user_id
), letmoe AS (
  SELECT DISTINCT s.user_id FROM sessions s JOIN member m ON m.id = s.user_id
  WHERE s.client_id = '8775a75c75f1ed71df3a0fea099f280f'
)
SELECT json_build_object(
  'user_id', m.id,
  'registered_at', m.created_at,
  'registered_day_count', (SELECT least(w.at, w.until)::date FROM w) - m.created_at::date,
  'has_visited_letmoe', l.user_id IS NOT NULL,
  'checkin_count', coalesce(c.days, 0),
  'longest_checkin_streak', coalesce(c.longest, 0),
  'moyu', json_build_object('checkin_count', coalesce(mc.days, 0)))
FROM member m
LEFT JOIN checkins c ON c.user_id = m.id
LEFT JOIN letmoe l ON l.user_id = m.id
LEFT JOIN moyu_checkin mc ON mc.user_id = m.id;
