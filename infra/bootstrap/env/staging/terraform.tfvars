# ほかの層（auth、common、individual）の base と同じ値にする。
base = {
  project_id  = "go-sample"
  environment = "staging"
  aws_region  = "ap-northeast-1"
}

# 削除保護は本番だけ true にする（state のバケットを中身ごと削除できなくする）。
deletion_protection = false
