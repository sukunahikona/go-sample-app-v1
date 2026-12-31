-- アプリが接続する DB ユーザー app_user。必要な表の読み書きだけを許可し、
-- 表の作成や削除、ロールの定義の変更はできない。表を増やしたら、その表を作るファイルか、ここに権限を足す。
-- パスワードは SQL に書かず、環境変数 APP_DB_PASSWORD から読む。何度実行してもよい。
\getenv app_password APP_DB_PASSWORD
\if :{?app_password}
\else
    DO $$ BEGIN RAISE EXCEPTION 'APP_DB_PASSWORD を設定して実行する'; END $$;
\endif

SELECT 'CREATE ROLE app_user LOGIN'
WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'app_user') \gexec
ALTER ROLE app_user PASSWORD :'app_password';

GRANT SELECT, INSERT, UPDATE ON tasks TO app_user;
GRANT SELECT ON roles TO app_user;
-- users で更新できるのは個人情報の列だけ。sub は書き換えられない。
GRANT SELECT, INSERT, UPDATE (name, address) ON users TO app_user;
GRANT SELECT, INSERT ON user_role_relations TO app_user;
GRANT USAGE ON SEQUENCE tasks_id_seq, users_id_seq TO app_user;
