
output "function_name" {
  description = "Application Lambda function name."
  value       = aws_lambda_function.api.function_name
}

output "function_arn" {
  description = "Application Lambda ARN."
  value       = aws_lambda_function.api.arn
}

output "execution_role_arn" {
  description = "Lambda execution role ARN."
  value       = aws_iam_role.api.arn
}

output "api_id" {
  description = "API Gateway HTTP API ID."
  value       = aws_apigatewayv2_api.users.id
}

output "api_endpoint" {
  description = "API Gateway base URL."
  value       = aws_apigatewayv2_api.users.api_endpoint
}

output "get_users_url" {
  description = "Public GET /users endpoint."
  value       = "${aws_apigatewayv2_api.users.api_endpoint}/users"
}

