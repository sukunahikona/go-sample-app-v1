# 認証（Cognito）の層。ユーザー情報を持つので、基盤（common）やアプリ（individual）を
# destroy しても残るように、state を分ける。VPC には依存しない。
module "cognito" {
  source = "../../modules/cognito"

  base    = var.base
  cognito = var.cognito
}
