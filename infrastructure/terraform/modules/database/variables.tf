variable "name_prefix" {
  description = "Prefix for database resources."
  type        = string
}

variable "private_subnet_ids" {
  description = "Private subnet IDs for RDS."
  type        = list(string)

  validation {
    condition     = length(var.private_subnet_ids) >= 2
    error_message = "At least two private subnets are required."
  }
}

variable "database_security_group_id" {
  description = "Security group ID for PostgreSQL."
  type        = string
}

variable "database_name" {
  description = "PostgreSQL database name."
  type        = string
  default     = "usersdb"
}

variable "database_port" {
  description = "PostgreSQL port."
  type        = number
  default     = 5432

  validation {
    condition     = var.database_port == 5432
    error_message = "The security group configuration currently supports PostgreSQL port 5432 only."
  }
}

variable "master_username" {
  description = "RDS administrator username."
  type        = string
  default     = "appadmin"
}

variable "application_username" {
  description = "PostgreSQL application username."
  type        = string
  default     = "users_app"

  validation {
    condition     = var.application_username == "users_app"
    error_message = "The application and migration adapters require the users_app role."
  }
}

variable "instance_class" {
  description = "RDS instance class."
  type        = string
  default     = "db.t4g.micro"
}

variable "allocated_storage" {
  description = "Allocated storage in GiB."
  type        = number
  default     = 20
}

variable "backup_retention_period" {
  description = "Number of days to retain automated backups."
  type        = number
  default     = 1
}

variable "tags" {
  description = "Additional resource tags."
  type        = map(string)
  default     = {}
}

variable "application_password_revision" {
  description = "Explicit, monotonically increasing rotation revision; changing it creates a new application password."
  type        = number
  default     = 1

  validation {
    condition     = var.application_password_revision >= 1 && floor(var.application_password_revision) == var.application_password_revision
    error_message = "application_password_revision must be a positive integer."
  }
}

variable "final_snapshot_identifier" {
  description = "Name reserved for a final RDS snapshot; change to a fresh unique name before any intentional teardown."
  type        = string
}
