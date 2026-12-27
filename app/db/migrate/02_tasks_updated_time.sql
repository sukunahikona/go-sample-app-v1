-- updated_time を追加する前に作った DB 用。app/ で一度だけ実行する:
--   docker compose exec -T db psql -U app -d app -v ON_ERROR_STOP=1 < db/migrate/02_tasks_updated_time.sql
BEGIN;
ALTER TABLE tasks RENAME COLUMN created_at TO created_time;
ALTER TABLE tasks ADD COLUMN updated_time TIMESTAMPTZ NOT NULL DEFAULT now();
UPDATE tasks SET updated_time = created_time;
COMMIT;
