
locals {
  resource_prefix = "${var.project_name}-${var.environment}"

  common_tags = {
    Environment = var.environment
  }
}

# CloudFormation continues to own the existing deployed environment.
# This separate Terraform root is an offline educational alternative.
module "network" {
  source = "./modules/network"

  name_prefix = local.resource_prefix
  aws_region  = var.aws_region

  vpc_cidr              = "10.20.0.0/16"
  private_subnet_a_cidr = "10.20.1.0/24"
  private_subnet_b_cidr = "10.20.2.0/24"

  tags = local.common_tags
}

module "database" {
  source = "./modules/database"

  name_prefix                = local.resource_prefix
  private_subnet_ids         = module.network.private_subnet_ids
  database_security_group_id = module.network.database_security_group_id

  database_name        = "usersdb"
  database_port        = 5432
  master_username      = "appadmin"
  application_username = "users_app"

  instance_class          = "db.t4g.micro"
  allocated_storage       = 20
  backup_retention_period = 1

  application_password_revision = var.application_password_revision
  final_snapshot_identifier     = var.final_snapshot_identifier != "" ? var.final_snapshot_identifier : "${local.resource_prefix}-final-snapshot"

  tags = local.common_tags
}
