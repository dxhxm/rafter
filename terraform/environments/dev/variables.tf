variable "aws_region" {
  description = "AWS region for all resources."
  type        = string

  validation {
    condition     = can(regex("^[a-z]{2}(-[a-z]+)+-[0-9]$", var.aws_region))
    error_message = "aws_region must look like us-east-1 or eu-west-2."
  }
}

variable "environment" {
  description = "Environment name, used in tags."
  type        = string
  default     = "dev"
}

variable "repository_name" {
  description = "Name of the ECR repository for Rafter."
  type        = string
  default     = "rafter"
}

