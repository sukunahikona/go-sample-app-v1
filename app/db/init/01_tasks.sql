CREATE TABLE tasks (
    id         SERIAL PRIMARY KEY,
    title      TEXT        NOT NULL,
    assignee   TEXT,
    status     TEXT        NOT NULL CHECK (status IN ('todo', 'doing', 'done')),
    due_date   DATE,
    created_time TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_time TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO tasks (title, assignee, status, due_date) VALUES
    ('画面レイアウトを作る',   '佐藤', 'done',  '2026-12-20'),
    ('ダッシュボードを追加',   '鈴木', 'done',  '2026-12-24'),
    ('DBから一覧を取得する',   '佐藤', 'doing', '2026-12-28'),
    ('登録フォームを作る',     '高橋', 'todo',  '2027-01-08'),
    ('エラー画面を用意する',   NULL,   'todo',  NULL);
