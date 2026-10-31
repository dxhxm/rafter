variable "github_org" {
  description = "GitHub username or organization that owns the repository."
  type        = string

  validation {
    condition     = can(regex("^[A-Za-z0-9](?:[A-Za-z0-9-]{0,37}[A-Za-z0-9])?$", var.github_org))
    error_message = "github_org must be a valid GitHub username or organization name."
  }
}

variable "github_repo" {
  description = "Repository name (without the owner), e.g. \"rafter\"."
  type        = string

  validation {
    condition     = can(regex("^[A-Za-z0-9._-]+$", var.github_repo))
    error_message = "github_repo must be a valid GitHub repository name."
  }
}

variable "allowed_ref" {
  description = "Only workflow runs on this git ref may assume the role."
  type        = string
  default     = "refs/heads/main"
}

variable "ecr_repository_arn" {
  description = "ARN of the single ECR repository this role is allowed to push to."
  type        = string
}

variable "role_name" {
  description = "Name of the IAM role GitHub Actions will assume."
  type        = string
  default     = "rafter-github-actions"
}