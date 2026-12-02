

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

resource "aws_iam_role" "database_admin" {
  name = "${var.function_name}-execution-role"

  assume_role_policy = (
    data.aws_iam_policy_document.assume_role.json
  )

  tags = var.tags
}

# ==========================================
# VPC and CloudWatch Permissions
# ==========================================

resource "aws_iam_role_policy_attachment" "vpc_execution" {
  role = aws_iam_role.database_admin.name

  policy_arn = (
    "arn:aws:iam::aws:policy/service-role/AWSLambdaVPCAccessExecutionRole"
  )
}

# ==========================================
# Secrets Manager Permissions
# ==========================================

data "aws_iam_policy_document" "secrets" {
  statement {
    sid    = "ReadDatabaseCredentials"
    effect = "Allow"

    actions = [
      "secretsmanager:GetSecretValue"
    ]

    resources = [
      var.master_secret_arn,
      var.application_secret_arn
    ]
  }
}

resource "aws_iam_role_policy" "secrets" {
  name = "${var.function_name}-secrets-policy"

  role = aws_iam_role.database_admin.id

  policy = data.aws_iam_policy_document.secrets.json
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
  role   = aws_iam_role.database_admin.id
  policy = data.aws_iam_policy_document.deny_function_eni.json
}
