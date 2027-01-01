-- ログイン状態。Cookie にはセッション ID だけを持たせて、中身はここに置く。
-- ID はそのまま保存せず、ハッシュを保存する（DB を読まれても、Cookie を作れないようにするため）。
-- refresh_token は Cognito のリフレッシュトークンで、アプリが暗号化したものを保存する。
-- refresh_time を過ぎたら、Cognito に確認して email と sysadmin を取り直す。
-- email は画面の表示用。期限の切れた行は、バッチ（cleanup-sessions）が削除する。
CREATE TABLE sessions (
    id_hash       TEXT        PRIMARY KEY,
    user_id       INTEGER     NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    email         TEXT        NOT NULL,
    sysadmin      BOOLEAN     NOT NULL,
    refresh_token BYTEA       NOT NULL,
    refresh_time  TIMESTAMPTZ NOT NULL,
    expires_time  TIMESTAMPTZ NOT NULL,
    created_time  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- アプリ用の DB ユーザー（04_app_user.sql）に許可する操作。書き換えるのは、取り直した内容だけ。
GRANT SELECT, INSERT, DELETE, UPDATE (email, sysadmin, refresh_token, refresh_time) ON sessions TO app_user;
