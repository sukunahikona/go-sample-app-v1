-- ユーザー。認証の情報（メールアドレス、パスワード）は Cognito にあり、ここでは識別子（sub）だけを持つ。
-- 画面から追加したときと、初めてログインしたときに行ができる。
CREATE TABLE users (
    id           SERIAL PRIMARY KEY,
    sub          TEXT        NOT NULL UNIQUE,
    created_time TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ロール（権限の区分）の一覧。
CREATE TABLE roles (
    id          SERIAL PRIMARY KEY,
    name        TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL
);

-- ユーザーとロールの関連（n:m）。どのロールもないユーザーは、一般の利用者。
-- Cognito の sysadmin グループの利用者は、ここに行がなくてもすべての権限を使える。
CREATE TABLE user_role_relations (
    user_id      INTEGER     NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role_id      INTEGER     NOT NULL REFERENCES roles (id),
    created_time TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, role_id)
);

-- 名前は models/user の RoleAdmin と合わせる。
INSERT INTO roles (name, description) VALUES ('admin', 'ユーザーを追加できる');
