locals {
  name_prefix = "${var.base.project_id}-${var.base.environment}"
}

# 最新の Amazon Linux 2023（標準版、arm64）。SSM Agent が最初から入っている。
data "aws_ssm_parameter" "al2023" {
  name = "/aws/service/ami-amazon-linux-latest/al2023-ami-kernel-default-arm64"
}

# 踏み台。SSH は使わず、SSM Session Manager で接続する。
resource "aws_instance" "bastion" {
  ami                    = data.aws_ssm_parameter.al2023.insecure_value
  instance_type          = var.bastion.instance_type
  subnet_id              = var.subnet_id
  iam_instance_profile   = aws_iam_instance_profile.bastion.name
  vpc_security_group_ids = [aws_security_group.bastion.id, var.db_client_security_group_id]

  # public subnet から IGW 経由で SSM に接続するため、パブリック IP が必要。
  associate_public_ip_address = true

  metadata_options {
    http_tokens = "required"
  }

  root_block_device {
    encrypted = true

    tags = {
      Name = "${local.name_prefix}-bastion-root"
    }
  }

  tags = {
    Name = "${local.name_prefix}-bastion"
  }

  # 新しい AMI が公開されるたびに、作り直しにならないようにする。
  lifecycle {
    ignore_changes = [ami]
  }
}
