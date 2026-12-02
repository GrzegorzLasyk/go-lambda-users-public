
# ==========================================
# Lambda Trust Policy
# ==========================================

data "aws_iam_policy_document" "assume_role" {
  statement {
    effect = "Allow"

    actions = [
      "sts:AssumeRole"
    ]

    principals {
      type = "Service"

      identifiers = [
        "lambda.amazonaws.com"
      ]
    }
  }
}

# ==========================================
# Lambda Execution Role
# ==========================================

resource "aws_iam_role" "api" {
  name = "${var.function_name}-execution-role"

  assume_role_policy = (
    data.aws_iam_policy_document.assume_role.json
  )

  tags = var.tags
}

# ==========================================
# Basic Logging Permissions
# ==========================================

resource "aws_iam_role_policy_attachment" "logging" {
  role = aws_iam_role.api.name

  policy_arn = (
    "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
  )
}

# ==========================================
# Lambda VPC Permissions
# ==========================================

resource "aws_iam_role_policy_attachment" "vpc" {
  role = aws_iam_role.api.name

  policy_arn = (
    "arn:aws:iam::aws:policy/service-role/AWSLambdaVPCAccessExecutionRole"
  )
}

# ==========================================
# Secrets Manager Permissions
# ==========================================

data "aws_iam_policy_document" "application_secret" {
  statement {
    sid    = "ReadApplicationDatabaseCredentials"
    effect = "Allow"

    actions = [
      "secretsmanager:GetSecretValue"
    ]

    resources = [
      var.application_secret_arn
    ]
  }
}

resource "aws_iam_role_policy" "application_secret" {
  name = "${var.function_name}-secret-read"

  role   = aws_iam_role.api.id
  policy = data.aws_iam_policy_document.application_secret.json
}

# AWS VPC access policy permits Lambda service to manage ENIs, but code
# executing inside the function does not need these EC2 permissions.
# lambda:SourceFunctionArn is set only for requests made by function code.
data "aws_partition" "current" {}
data "aws_region" "current" {}
data "aws_caller_identity" "current" {}

data "aws_iam_policy_document" "deny_function_eni" {
  statement {
    sid    = "DenyENIOperationsFromFunctionCode"
    effect = "Deny"

    actions = [
      "ec2:CreateNetworkInterface",
      "ec2:DeleteNetworkInterface",
      "ec2:DescribeNetworkInterfaces",
      "ec2:DescribeSubnets",
      "ec2:DetachNetworkInterface",
      "ec2:AssignPrivateIpAddresses",
      "ec2:UnassignPrivateIpAddresses"
    ]

    resources = ["*"]

    condition {
      test     = "ArnEquals"
      variable = "lambda:SourceFunctionArn"
      values = [
        "arn:${data.aws_partition.current.partition}:lambda:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:function:${var.function_name}"
      ]
    }
  }
}

resource "aws_iam_role_policy" "deny_function_eni" {
  name   = "${var.function_name}-deny-function-eni"
  role   = aws_iam_role.api.id
  policy = data.aws_iam_policy_document.deny_function_eni.json
}
