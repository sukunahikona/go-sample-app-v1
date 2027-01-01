# 全層で同じ値にする。
base = {
  project_id  = "go-sample"
  environment = "staging"
  aws_region  = "ap-northeast-1"
}

cognito = {
  # 削除保護は本番だけ true にする。true の間は destroy できない（false にして apply してから）。
  deletion_protection = false

  # パスワードの条件。本番では強くする。
  password_policy = {
    minimum_length    = 8 # 最小文字数（Cognito の下限は 6）
    require_lowercase = true
    require_uppercase = true
    require_numbers   = true
    require_symbols   = false

    # 招待メールの仮パスワードが使える日数。
    temporary_password_validity_days = 7
  }

  # 手元の Docker から Cognito でログインするための URL。本番では指定しない。
  local_app_url = "http://localhost:8080"

  # そのクライアントでログインを保つ時間。アプリ側の上限（24 時間）より長くしても延びない。
  local_refresh_token_hours = 24
}
