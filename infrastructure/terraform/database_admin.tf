# ==========================================
# Terraform-only Database Admin Lambda
# ==========================================

variable "db_admin_artifact_bucket" {
  description = "Existing S3 bucket for a Terraform-specific DB Admin Lambda ZIP."
  type        = string
  default     = "go-users-artifacts-artifactsbucket-uwftpliq3dni"
}

variable "db_admin_artifact_key" {
  description = "S3 key for the Terraform-specific binary built from cmd/db-admin-terraform."
  type        = string
  default     = "db-admin-terraform/REPLACE_WITH_ARTIFACT_HASH.zip"
}

variable "db_migration_version" {
  description = "Explicit migration version; changing it triggers a new invocation."
  type        = string
  default     = "not-configured"
}

variable "enable_database_initialization" {
  description = "Dangerous: explicitly enable SQL role bootstrap and migrations on apply."
  type        = bool
  default     = false
}

module "database_admin" {
  source = "./modules/database_admin"

  # Distinct from CloudFormation-managed go-users-db-admin.
  function_name = "${local.resource_prefix}-db-admin"

  artifact_bucket = var.db_admin_artifact_bucket
  artifact_key    = var.db_admin_artifact_key

  private_subnet_ids       = module.network.private_subnet_ids
  lambda_security_group_id = module.network.lambda_security_group_id

  master_secret_arn      = module.database.master_secret_arn
  application_secret_arn = module.database.application_secret_arn
  database_host          = module.database.database_endpoint
  database_port          = module.database.database_port
  database_name          = module.database.database_name

  # Terraform invocation passes configuration as JSON event (no passwords).
  environment_variables = {}

  tags = local.common_tags
}

# ==========================================
# Controlled database initialization
# ==========================================

resource "aws_lambda_invocation" "database_initialization" {
  count = var.enable_database_initialization ? 1 : 0

  function_name   = module.database_admin.function_name
  lifecycle_scope = "CREATE_ONLY"

  input = jsonencode({
    operation         = "initialize"
    database_host     = module.database.database_endpoint
    database_port     = module.database.database_port
    database_name     = module.database.database_name
    master_secret_arn = module.database.master_secret_arn
    app_secret_arn    = module.database.application_secret_arn
  })

  # Do not run on every plan/apply. Run only on first creation or change
  # of an explicitly versioned migration package / DB Admin artifact.
  triggers = {
    migration_version     = var.db_migration_version
    artifact_key          = var.db_admin_artifact_key
    app_secret_version_id = module.database.application_secret_version_id
  }

  # Wait for the complete network (including SG rules and VPC endpoints),
  # RDS, and the actual application secret version before invoking SQL.
  depends_on = [
    module.network,
    module.database,
    module.database_admin
  ]

  lifecycle {
    precondition {
      condition = (
        var.db_migration_version != "not-configured" &&
        !strcontains(var.db_admin_artifact_key, "REPLACE_WITH_ARTIFACT_HASH")
      )
      error_message = "Set a real Terraform DB Admin ZIP key and migration version before enabling initialization."
    }

    postcondition {
      condition     = try(jsondecode(self.result).status == "SUCCESS", false)
      error_message = "Database initialization did not return status SUCCESS; check DB Admin Lambda logs."
    }
  }
}
