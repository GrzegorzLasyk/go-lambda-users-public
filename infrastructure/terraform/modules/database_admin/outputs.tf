

output "function_name" {
  description = "Database Admin Lambda function name."
  value       = aws_lambda_function.database_admin.function_name
}

output "function_arn" {
  description = "Database Admin Lambda ARN."
  value       = aws_lambda_function.database_admin.arn
}

output "execution_role_arn" {
  description = "Database Admin Lambda execution role ARN."
  value       = aws_iam_role.database_admin.arn
}

output "log_group_name" {
  description = "Database Admin Lambda log group."
  value       = aws_cloudwatch_log_group.database_admin.name
}
