output "api_lambda_name" {
  description = "API Lambda name, or null when the API is disabled."
  value       = var.enable_api ? module.api[0].function_name : null
}

output "api_lambda_arn" {
  description = "API Lambda ARN, or null when the API is disabled."
  value       = var.enable_api ? module.api[0].function_arn : null
}

output "api_gateway_id" {
  description = "API Gateway ID, or null when the API is disabled."
  value       = var.enable_api ? module.api[0].api_id : null
}

output "api_endpoint" {
  description = "API Gateway base URL, or null when the API is disabled."
  value       = var.enable_api ? module.api[0].api_endpoint : null
}

output "get_users_url" {
  description = "GET /users URL, or null when the API is disabled."
  value       = var.enable_api ? module.api[0].get_users_url : null
}
