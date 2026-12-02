variable "aws_region" {
  description = "AWS region used by the infrastructure."
  type        = string
  default     = "eu-north-1"

  validation {
    condition     = var.aws_region == "eu-north-1"
    error_message = "This educational deployment embeds the eu-north-1 RDS CA bundle; only eu-north-1 is supported."
  }
}

variable "project_name" {
  description = "Project name used for resource naming and tagging."
  type        = string
  default     = "go-lambda-users"
}

variable "environment" {
  description = "Deployment environment."
  type        = string
  default     = "dev"
}

# A revision is NOT an automatic credential rotation schedule. Changing it
# updates the secret and must be coordinated with SQL bootstrap and clients.
variable "application_password_revision" {
  description = "Manually controlled application password revision. Increment only during a planned rotation."
  type        = number
  default     = 1

  validation {
    condition     = var.application_password_revision >= 1 && floor(var.application_password_revision) == var.application_password_revision
    error_message = "application_password_revision must be a positive integer."
  }
}

variable "final_snapshot_identifier" {
  description = "Explicit final snapshot identifier; choose a fresh unique identifier before any permitted teardown."
  type        = string
  default     = ""
}
