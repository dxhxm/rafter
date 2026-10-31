output "ecr_repository_url" {
  description = "Push images here (docker tag and docker push)."
  value       = module.ecr.repository_url
}

output "ecr_repository_arn" {
  description = "ARN of the ECR repository."
  value       = module.ecr.repository_arn
}

output "aws_account_id" {
  description = "The AWS account Terraform is currently using. Compare against the console's account menu."
  value       = data.aws_caller_identity.current.account_id
}

output "aws_region" {
  description = "The region resources were created in."
  value       = var.aws_region
}

