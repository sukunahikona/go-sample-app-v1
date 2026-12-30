# バケットは infra/bootstrap で作成する。
# backend では変数を使えないため、バケット名は直接書く。
terraform {
  backend "s3" {
    bucket       = "go-sample-tfstate-staging"
    key          = "common/staging/terraform.tfstate"
    region       = "ap-northeast-1"
    encrypt      = true
    use_lockfile = true
  }
}
