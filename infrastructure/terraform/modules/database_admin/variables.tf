

variable "function_name" {
  description = "Database administration Lambda name."
  type        = string
}

variable "artifact_bucket" {
  description = "S3 bucket containing the Lambda ZIP."
  type        = string
}

variable "artifact_key" {
  description = "S3 key of the Lambda ZIP artifact."
  type        = string
}

variable "private_subnet_ids" {
  description = "Private subnets for the Lambda."
  type        = list(string)
}

variable "lambda_security_group_id" {
  description = "Security group used by the Lambda."
  type        = string
}

variable "master_secret_arn" {
  description = "ARN of the RDS administrator secret."
  type        = string
}

variable "application_secret_arn" {
  description = "ARN of the application database secret."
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

variable "environment_variables" {
  description = "Environment variables for the Go adapter."
  type        = map(string)
  default     = {}
}

variable "tags" {
  description = "Resource tags."
  type        = map(string)
  default     = {}
}
