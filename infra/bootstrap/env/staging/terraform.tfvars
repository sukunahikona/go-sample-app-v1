# ほかの層（auth、common、individual）の base と同じ値にする。
base = {
  project_id  = "go-sample"
  environment = "staging"
  aws_region  = "ap-northeast-1"
}

# 削除保護は本番だけ true にする（state のバケットを中身ごと削除できなくする）。
deletion_protection = false

# infra/individual の github と同じ値にする。OIDC トークンの sub には、オーナーとリポジトリの ID が含まれる。
github = {
  org     = "sukunahikona"
  org_id  = "127575809"
  repo    = "go-sample-app-v1"
  repo_id = "1511827842"
}
