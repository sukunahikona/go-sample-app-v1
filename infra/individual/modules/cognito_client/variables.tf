variable "base" {
  type = object({
    project_id  = string
    environment = string
  })
}

variable "user_pool_id" {
  type = string
}

variable "app_url" {
  type = string
}

# このアプリのクライアントで、ログインを保つ時間（リフレッシュトークンの有効期間）。
variable "refresh_token_hours" {
  type = number
}
