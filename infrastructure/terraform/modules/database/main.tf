

# ==========================================
# DB Subnet Group
# ==========================================

resource "aws_db_subnet_group" "main" {
  name       = "${var.name_prefix}-db-subnet-group"
  subnet_ids = var.private_subnet_ids

  description = "Private subnets for PostgreSQL RDS."

  tags = merge(var.tags, {
    Name = "${var.name_prefix}-db-subnet-group"
  })
}

# ==========================================
# PostgreSQL RDS
# ==========================================

resource "aws_db_instance" "postgres" {
  identifier = "${var.name_prefix}-postgres"

  engine         = "postgres"
  instance_class = var.instance_class

  db_name  = var.database_name
  username = var.master_username
  port     = var.database_port

  manage_master_user_password = true

  allocated_storage = var.allocated_storage
  storage_type      = "gp2"
  storage_encrypted = true

  db_subnet_group_name   = aws_db_subnet_group.main.name
  vpc_security_group_ids = [var.database_security_group_id]

  publicly_accessible = false
  multi_az            = false

  backup_retention_period = var.backup_retention_period

  auto_minor_version_upgrade = true

  # Protect RDS from accidental deletion.
  deletion_protection       = true
  skip_final_snapshot       = false
  final_snapshot_identifier = var.final_snapshot_identifier
  copy_tags_to_snapshot     = true

  tags = merge(var.tags, {
    Name = "${var.name_prefix}-postgres"
  })

  lifecycle {
    prevent_destroy = true
  }
}

# ==========================================
# Application Password
# ==========================================

ephemeral "random_password" "application" {
  length  = 32
  special = false
}

# ==========================================
# Application Secret
# ==========================================

resource "aws_secretsmanager_secret" "application" {
  name = "${var.name_prefix}-application-db"

  description = "PostgreSQL credentials for the application."

  recovery_window_in_days = 7

  tags = merge(var.tags, {
    Name = "${var.name_prefix}-application-db"
  })
}

resource "aws_secretsmanager_secret_version" "application" {
  secret_id = aws_secretsmanager_secret.application.id

  # The plaintext password is passed to the provider but not stored in state.
  # The write-only version counter is persisted, so rotation is explicit.
  secret_string_wo = jsonencode({
    username = var.application_username
    password = ephemeral.random_password.application.result
  })
  secret_string_wo_version = var.application_password_revision
}
