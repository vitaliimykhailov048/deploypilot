output "db_endpoint" {
  description = "Postgres endpoint."
  value       = aws_db_instance.postgres.endpoint
}

output "db_name" {
  description = "Initial database name."
  value       = aws_db_instance.postgres.db_name
}

output "ecr_repository_url" {
  description = "URL of the application's ECR repository."
  value       = aws_ecr_repository.app.repository_url
}

output "database_url" {
  description = "Postgres URL ready to pass to the app."
  value       = format("postgres://%s:%s@%s/%s?sslmode=require",
    var.db_username,
    var.db_password,
    aws_db_instance.postgres.endpoint,
    aws_db_instance.postgres.db_name,
  )
  sensitive = true
}
