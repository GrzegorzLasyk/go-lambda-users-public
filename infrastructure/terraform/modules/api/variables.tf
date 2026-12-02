variable "function_name" {
  description = "Application Lambda function name."
  type        = string
}

variable "api_name" {
  description = "API Gateway HTTP API name."
  type        = string
}

variable "artifact_bucket" {
  description = "S3 bucket containing the Lambda ZIP."
  type        = string
}

variable "artifact_key" {
  description = "S3 key of the Lambda ZIP."
  type        = string
}

variable "private_subnet_ids" {
  description = "Private subnets for Lambda."
  type        = list(string)
}

variable "lambda_security_group_id" {
  description = "Security group for Lambda."
  type        = string
}

variable "database_host" {
  description = "PostgreSQL hostname."
  type        = string
}

variable "database_port" {
  description = "PostgreSQL port."
  type        = number
}

variable "database_name" {
  description = "PostgreSQL database name."
  type        = string
}

variable "application_secret_arn" {
  description = "ARN of the application database secret."
  type        = string
}

variable "tags" {
  description = "Resource tags."
  type        = map(string)
  default     = {}
}

variable "credential_revision" {
  description = "Non-sensitive Secrets Manager version ID used to refresh Lambda configuration after a managed credential change."
  type        = string
}

variable "reserved_concurrent_executions" {
  description = "Maximum concurrent Lambda executions, set conservatively for a small RDS."
  type        = number
  default     = 2

  validation {
    condition     = var.reserved_concurrent_executions >= 1 && var.reserved_concurrent_executions <= 10 && floor(var.reserved_concurrent_executions) == var.reserved_concurrent_executions
    error_message = "Choose an integer Lambda concurrency bound from 1 to 10."
  }
}

variable "api_throttling_rate_limit" {
  description = "HTTP API default route requests per second; adjust after measuring DB load."
  type        = number
  default     = 5

  validation {
    condition     = var.api_throttling_rate_limit > 0 && var.api_throttling_rate_limit <= 20
    error_message = "Choose a positive API throttling rate no greater than 20 requests per second."
  }
}

variable "api_throttling_burst_limit" {
  description = "HTTP API default route burst capacity."
  type        = number
  default     = 10

  validation {
    condition     = var.api_throttling_burst_limit >= 1 && var.api_throttling_burst_limit <= 20 && floor(var.api_throttling_burst_limit) == var.api_throttling_burst_limit
    error_message = "Choose an integer API burst limit from 1 to 20."
  }
}
