[
  {
    "name": "${container_name}",
    "image": "${image}",
    "essential": true,
    "portMappings": [
      {
        "containerPort": ${container_port},
        "protocol": "tcp"
      }
    ],
    "environment": [
      {
        "name": "PORT",
        "value": "${container_port}"
      },
      {
        "name": "RUN_MODE",
        "value": "prod"
      },
      {
        "name": "DB_HOST",
        "value": "${db_host}"
      },
      {
        "name": "DB_PORT",
        "value": "5432"
      },
      {
        "name": "DB_NAME",
        "value": "${db_name}"
      },
      {
        "name": "DB_SSLMODE",
        "value": "verify-full"
      }
    ],
    "secrets": [
      {
        "name": "DB_USER",
        "valueFrom": "${db_secret_arn}:username::"
      },
      {
        "name": "DB_PASSWORD",
        "valueFrom": "${db_secret_arn}:password::"
      },
      {
        "name": "XSRF_KEY",
        "valueFrom": "${xsrf_secret_arn}"
      }
    ],
    "logConfiguration": {
      "logDriver": "awslogs",
      "options": {
        "awslogs-group": "${log_group_name}",
        "awslogs-region": "${region}",
        "awslogs-stream-prefix": "app"
      }
    }
  }
]
