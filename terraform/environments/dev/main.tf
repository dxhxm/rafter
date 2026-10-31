provider "aws" {
  region = var.aws_region

  # Applied to every taggable resource, so you can find everything Rafter
  # created just by filtering on these tags in the console (Resource Groups
  # & Tag Editor).
  default_tags {
    tags = {
      Project     = "rafter"
      Environment = var.environment
      ManagedBy   = "terraform"
    }
  }
}

# A read-only lookup: which AWS account is Terraform currently talking to?
# This becomes an output below, so you can compare it to the account ID
# shown in the console's top-right account menu.
data "aws_caller_identity" "current" {}

module "ecr" {
  source = "../../modules/ecr"

  name = var.repository_name

  # Dev only: lets "terraform destroy" delete the repository even if it
  # still holds images. Do not set this in a real production environment.
  force_delete = true
}
