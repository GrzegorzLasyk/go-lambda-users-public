
variable "name_prefix" {
  description = "Prefix used for network resource names."
  type        = string
}

variable "aws_region" {
  description = "AWS region."
  type        = string

  validation {
    condition     = var.aws_region == "eu-north-1"
    error_message = "This educational network is supported in eu-north-1 only."
  }
}

variable "vpc_cidr" {
  description = "CIDR block for the VPC."
  type        = string
  default     = "10.20.0.0/16"
}

variable "private_subnet_a_cidr" {
  description = "CIDR block for private subnet A."
  type        = string
  default     = "10.20.1.0/24"
}

variable "private_subnet_b_cidr" {
  description = "CIDR block for private subnet B."
  type        = string
  default     = "10.20.2.0/24"
}

variable "tags" {
  description = "Additional resource tags."
  type        = map(string)
  default     = {}
}