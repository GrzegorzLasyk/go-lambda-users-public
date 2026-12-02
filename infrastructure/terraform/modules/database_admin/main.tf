
# ==========================================
# CloudWatch Log Group
# ==========================================

resource "aws_cloudwatch_log_group" "database_admin" {
  name = "/aws/lambda/${var.function_name}"

  retention_in_days = 7

  tags = var.tags
}

# ==========================================
# Database Admin Lambda
# ==========================================

resource "aws_lambda_function" "database_admin" {
  function_name = var.function_name

  description = "PostgreSQL initialization and migrations."

  role = aws_iam_role.database_admin.arn

  runtime       = "provided.al2023"
  handler       = "bootstrap"
  architectures = ["arm64"]

  memory_size = 256
  timeout     = 120

  s3_bucket = var.artifact_bucket
  s3_key    = var.artifact_key

  vpc_config {
    subnet_ids = var.private_subnet_ids

    security_group_ids = [
      var.lambda_security_group_id
    ]
  }

  dynamic "environment" {
    for_each = length(var.environment_variables) > 0 ? [1] : []

    content {
      variables = var.environment_variables
    }
  }

  tags = var.tags

  depends_on = [
    aws_iam_role_policy_attachment.vpc_execution,
    aws_iam_role_policy.secrets,
    aws_cloudwatch_log_group.database_admin
  ]
}
