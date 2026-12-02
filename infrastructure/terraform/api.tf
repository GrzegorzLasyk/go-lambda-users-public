
variable "api_artifact_bucket" {
  description = "Existing S3 deployment bucket, required when enable_api=true."
  type        = string
  default     = ""
}

variable "api_artifact_key" {
  description = "Versioned S3 key of the API Lambda ZIP, required when enable_api=true."
  type        = string
  default     = ""
}

variable "enable_api" {
  description = "Opt in to creating the API Lambda and public API Gateway."
  type        = bool
  default     = false
}

variable "use_preinitialized_database" {
  description = "Explicit assertion: database schema, users_app role and its password have been initialized OUTSIDE this Terraform run."
  type        = bool
  default     = false
}

# Require an explicit database initialization strategy before publishing API.
resource "terraform_data" "api_preflight" {
  count = var.enable_api ? 1 : 0

  lifecycle {
    precondition {
      condition     = var.enable_database_initialization != var.use_preinitialized_database
      error_message = "To publish API choose exactly one: enable_database_initialization=true OR use_preinitialized_database=true."
    }

    precondition {
      condition = (
        length(trimspace(var.api_artifact_bucket)) > 0 &&
        length(trimspace(var.api_artifact_key)) > 0 &&
        !strcontains(var.api_artifact_key, "REPLACE_WITH")
      )
      error_message = "Provide a real API artifact S3 bucket and key before enabling the API."
    }
  }

  # Wait for the database initialization when Terraform manages migrations.
  depends_on = [aws_lambda_invocation.database_initialization]
}

module "api" {
  count  = var.enable_api ? 1 : 0
  source = "./modules/api"

  function_name = "${local.resource_prefix}-get-users"
  api_name      = "${local.resource_prefix}-api"

  artifact_bucket = var.api_artifact_bucket
  artifact_key    = var.api_artifact_key

  private_subnet_ids       = module.network.private_subnet_ids
  lambda_security_group_id = module.network.lambda_security_group_id

  database_host          = module.database.database_endpoint
  database_port          = module.database.database_port
  database_name          = module.database.database_name
  application_secret_arn = module.database.application_secret_arn

  # Refresh Lambda configuration after a managed secret version changes.
  credential_revision = module.database.application_secret_version_id

  tags = local.common_tags

  depends_on = [
    terraform_data.api_preflight,
    aws_lambda_invocation.database_initialization,
    module.network,
    module.database
  ]
}
