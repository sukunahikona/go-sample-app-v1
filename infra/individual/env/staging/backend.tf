# バケットは common の bootstrap で作ったものを使う。
terraform {
  backend "s3" {
    bucket       = "go-sample-tfstate-staging"
    key          = "individual/staging/terraform.tfstate"
    region       = "ap-northeast-1"
    encrypt      = true
    use_lockfile = true
  }
}
