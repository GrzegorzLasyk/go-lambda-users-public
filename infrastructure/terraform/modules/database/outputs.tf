output "database_endpoint" {
  description = "PostgreSQL hostname."
  value       = aws_db_instance.postgres.address
}

output "database_port" {
  description = "PostgreSQL port."
  value       = aws_db_instance.postgres.port
}

output "database_name" {
  description = "PostgreSQL database name."
  value       = aws_db_instance.postgres.db_name
}

output "database_identifier" {
  description = "RDS instance identifier."
  value       = aws_db_instance.postgres.identifier
}

output "database_arn" {
  description = "RDS instance ARN."
  value       = aws_db_instance.postgres.arn
}

output "master_secret_arn" {
  description = "RDS-managed administrator secret ARN."
  value       = aws_db_instance.postgres.master_user_secret[0].secret_arn
}

output "application_secret_arn" {
  description = "Application database secret ARN."
  value       = aws_secretsmanager_secret.application.arn
}

# A non-sensitive ID that changes when the application secret version changes.
# Referencing it also ensures dependent modules wait for the secret VALUE.
output "application_secret_version_id" {
  description = "Version ID of the application secret, used for initialization ordering and credential revision."
  value       = aws_secretsmanager_secret_version.application.version_id
}
