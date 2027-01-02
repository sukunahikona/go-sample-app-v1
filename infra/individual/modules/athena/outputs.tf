output "workgroup_name" {
  value = aws_athena_workgroup.logs.name
}

output "database_name" {
  value = aws_glue_catalog_database.logs.name
}
