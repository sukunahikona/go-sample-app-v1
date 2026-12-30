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
