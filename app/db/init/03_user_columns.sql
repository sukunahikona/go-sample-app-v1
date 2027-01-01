-- ユーザーの個人情報（任意）。未入力は NULL。メールアドレスは Cognito にあるので、ここには持たない。
ALTER TABLE users
    ADD COLUMN name    TEXT CHECK (char_length(name) <= 100),
    ADD COLUMN address TEXT CHECK (char_length(address) <= 200);
