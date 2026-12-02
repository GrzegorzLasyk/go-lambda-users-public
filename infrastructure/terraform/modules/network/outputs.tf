output "vpc_id" {
  description = "ID of the VPC."
  value       = aws_vpc.main.id
}

output "private_subnet_ids" {
  description = "IDs of the private subnets."
  value = [
    aws_subnet.private["a"].id,
    aws_subnet.private["b"].id
  ]
}

output "lambda_security_group_id" {
  description = "Security group ID for Lambda."
  value       = aws_security_group.lambda.id
}

output "database_security_group_id" {
  description = "Security group ID for PostgreSQL."
  value       = aws_security_group.database.id
}

output "endpoints_security_group_id" {
  description = "Security group ID for interface endpoints."
  value       = aws_security_group.endpoints.id
}

output "secretsmanager_endpoint_id" {
  description = "Secrets Manager VPC endpoint ID."
  value       = aws_vpc_endpoint.secretsmanager.id
}

output "s3_endpoint_id" {
  description = "S3 VPC endpoint ID."
  value       = aws_vpc_endpoint.s3.id
}
