
output "project_name" {
  description = "Project name."
  value       = var.project_name
}

output "aws_region" {
  description = "AWS region."
  value       = var.aws_region
}

output "environment" {
  description = "Deployment environment."
  value       = var.environment
}

output "vpc_id" {
  description = "VPC ID."
  value       = module.network.vpc_id
}

output "private_subnet_ids" {
  description = "Private subnet IDs."
  value       = module.network.private_subnet_ids
}

output "lambda_security_group_id" {
  description = "Lambda security group ID."
  value       = module.network.lambda_security_group_id
}

output "database_security_group_id" {
  description = "Database security group ID."
  value       = module.network.database_security_group_id
}
