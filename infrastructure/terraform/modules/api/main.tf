# ==========================================
# CloudWatch Logs
# ==========================================

resource "aws_cloudwatch_log_group" "api" {
  name              = "/aws/lambda/${var.function_name}"
  retention_in_days = 7

  tags = var.tags
}

# ==========================================
# Application Lambda
# ==========================================

resource "aws_lambda_function" "api" {
  function_name = var.function_name

  description = "Returns users from PostgreSQL."

  role = aws_iam_role.api.arn

  runtime       = "provided.al2023"
  handler       = "bootstrap"
  architectures = ["arm64"]

  package_type = "Zip"

  memory_size                    = 256
  timeout                        = 20
  reserved_concurrent_executions = var.reserved_concurrent_executions

  s3_bucket = var.artifact_bucket
  s3_key    = var.artifact_key

  vpc_config {
    subnet_ids = var.private_subnet_ids

    security_group_ids = [
      var.lambda_security_group_id
    ]
  }

  environment {
    variables = {
      DATABASE_HOST       = var.database_host
      DATABASE_PORT       = tostring(var.database_port)
      DATABASE_NAME       = var.database_name
      APP_SECRET_ARN      = var.application_secret_arn
      APP_SECRET_REVISION = var.credential_revision
    }
  }

  tags = var.tags

  depends_on = [
    aws_cloudwatch_log_group.api,
    aws_iam_role_policy_attachment.logging,
    aws_iam_role_policy_attachment.vpc,
    aws_iam_role_policy.application_secret
  ]
}

# ==========================================
# API Gateway HTTP API
# ==========================================

resource "aws_apigatewayv2_api" "users" {
  name          = var.api_name
  protocol_type = "HTTP"

  description = "HTTP API for Go users service."

  tags = var.tags
}

# ==========================================
# Lambda Proxy Integration
# ==========================================

resource "aws_apigatewayv2_integration" "users" {
  api_id = aws_apigatewayv2_api.users.id

  integration_type   = "AWS_PROXY"
  integration_method = "POST"

  integration_uri = aws_lambda_function.api.invoke_arn

  payload_format_version = "2.0"
}

# ==========================================
# GET /users Route
# ==========================================

resource "aws_apigatewayv2_route" "get_users" {
  api_id = aws_apigatewayv2_api.users.id

  route_key          = "GET /users"
  authorization_type = "NONE"

  target = (
    "integrations/${aws_apigatewayv2_integration.users.id}"
  )
}

# ==========================================
# Default Stage
# ==========================================

resource "aws_apigatewayv2_stage" "default" {
  api_id = aws_apigatewayv2_api.users.id

  name        = "$default"
  auto_deploy = true

  default_route_settings {
    throttling_rate_limit  = var.api_throttling_rate_limit
    throttling_burst_limit = var.api_throttling_burst_limit
  }

  tags = var.tags
}

# ==========================================
# API Gateway -> Lambda Permission
# ==========================================

resource "aws_lambda_permission" "api_gateway" {
  statement_id = "AllowAPIGatewayGetUsers"

  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.api.function_name

  principal = "apigateway.amazonaws.com"

  source_arn = (
    "${aws_apigatewayv2_api.users.execution_arn}/*/GET/users"
  )
}
