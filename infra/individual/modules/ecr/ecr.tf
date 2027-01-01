variable "base" {
  type = object({
    project_id  = string
    environment = string
  })
}

resource "aws_ecr_repository" "app" {
  name = "${var.base.project_id}-${var.base.environment}-app"

  # CI が latest を上書きする。
  image_tag_mutability = "MUTABLE"

  # 削除保護がなければ、イメージが残っていても destroy で削除される。
  force_delete = !var.deletion_protection

  image_scanning_configuration {
    scan_on_push = true
  }

  tags = {
    Name = "${var.base.project_id}-${var.base.environment}-app"
  }
}

resource "aws_ecr_lifecycle_policy" "app" {
  repository = aws_ecr_repository.app.name

  policy = jsonencode({
    rules = [{
      rulePriority = 1
      description  = "keep the last 10 images"
      selection = {
        tagStatus   = "any"
        countType   = "imageCountMoreThan"
        countNumber = 10
      }
      action = {
        type = "expire"
      }
    }]
  })
}

output "repository_url" {
  value = aws_ecr_repository.app.repository_url
}

output "repository_arn" {
  value = aws_ecr_repository.app.arn
}

# true にすると、イメージのあるリポジトリを削除できなくする。
variable "deletion_protection" {
  type = bool
}
