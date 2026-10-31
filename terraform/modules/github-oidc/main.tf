# AWS trusts tokens issued by GitHub's own OIDC token service. You create
# this once per AWS account; every repo's workflows can share it.
resource "aws_iam_openid_connect_provider" "github" {
  url            = "https://token.actions.githubusercontent.com"
  client_id_list = ["sts.amazonaws.com"]
  # GitHub rotates the certificate behind this URL periodically. AWS has
  # verified these thumbprints as valid for GitHub's OIDC endpoint; the
  # field is required by the IAM API even though AWS also validates the
  # certificate chain itself for well-known providers like this one.
  thumbprint_list = [
    "6938fd4d98bab03faadb97b34396831e3780aea1",
    "1c58a3a8518e8759bf075b76b750d4f2df264fcd",
  ]
}

# The trust policy: who is allowed to "become" this role, and under what
# proof. Only a workflow run from YOUR repo, on the allowed branch, using
# GitHub's own token service, qualifies.
data "aws_iam_policy_document" "trust" {
  statement {
    effect  = "Allow"
    actions = ["sts:AssumeRoleWithWebIdentity"]

    principals {
      type        = "Federated"
      identifiers = [aws_iam_openid_connect_provider.github.arn]
    }

    condition {
      test     = "StringEquals"
      variable = "token.actions.githubusercontent.com:aud"
      values   = ["sts.amazonaws.com"]
    }

    condition {
      test     = "StringLike"
      variable = "token.actions.githubusercontent.com:sub"
      values   = ["repo:${var.github_org}/${var.github_repo}:ref:${var.allowed_ref}"]
    }
  }
}

resource "aws_iam_role" "github_actions" {
  name               = var.role_name
  assume_role_policy = data.aws_iam_policy_document.trust.json

  # Belt and suspenders beyond the trust policy's branch restriction:
  # even a valid token can't be used to sit in a session forever.
  max_session_duration = 3600
}

# What the role is allowed to DO, once assumed. Scoped to exactly one
# ECR repository, never "*".
data "aws_iam_policy_document" "ecr_push" {
  statement {
    sid    = "GetAuthToken"
    effect = "Allow"
    # ECR requires this specific action to target "*" — it's how any
    # caller proves who they are to the Docker login step, and it grants
    # no access to any repository by itself.
    actions   = ["ecr:GetAuthorizationToken"]
    resources = ["*"]
  }

  statement {
    sid    = "PushPullOneRepository"
    effect = "Allow"
    actions = [
      "ecr:BatchCheckLayerAvailability",
      "ecr:GetDownloadUrlForLayer",
      "ecr:BatchGetImage",
      "ecr:PutImage",
      "ecr:InitiateLayerUpload",
      "ecr:UploadLayerPart",
      "ecr:CompleteLayerUpload",
      "ecr:DescribeRepositories",
    ]
    resources = [var.ecr_repository_arn]
  }
}

resource "aws_iam_role_policy" "ecr_push" {
  name   = "ecr-push-rafter"
  role   = aws_iam_role.github_actions.id
  policy = data.aws_iam_policy_document.ecr_push.json
}