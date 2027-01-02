locals {
  service     = "family-video"
  env         = "dev"
  name_prefix = "${local.service}-${local.env}"
}

provider "aws" {
  region              = "ap-northeast-1"
  allowed_account_ids = [var.aws_account_id]

  default_tags {
    tags = {
      service = local.service
      env     = local.env
    }
  }
}

module "app" {
  source = "../../modules/app"

  name_prefix                     = local.name_prefix
  lambda_zip_path                 = "${path.root}/../../../../app/dist/lambda.zip"
  lambda_permissions_boundary_arn = "arn:aws:iam::${var.aws_account_id}:policy/${local.name_prefix}-lambda-boundary"

  # 値の理由は docs/specs/security.md の Attack Protection にある
  lambda_reserved_concurrency = 2
  throttling_rate_limit       = 5
  throttling_burst_limit      = 10
  allowed_countries           = [] # GitHub のランナーから届くように、地域制限をかけない (ADR-0030)
}
