# 環境のロール (dev / prod) が、自分の環境のリソースを作って変えるための権限。
# 同じアカウントのほかの環境やプロジェクトを変えられないよう、名前かタグで絞る。
# prod を作るときは deploy_envs に足す。
locals {
  deploy_envs = toset(["dev"])

  env_prefixes = { for env in local.deploy_envs : env => "${local.service}-${env}" }

  lambda_boundary_arns = {
    for env, prefix in local.env_prefixes :
    env => "arn:aws:iam::${var.aws_account_id}:policy/${prefix}-lambda-boundary"
  }

  env_deploy_policies = {
    for env in local.deploy_envs : env => {
      deploy-iam = data.aws_iam_policy_document.deploy_iam[env].json
      deploy-app = data.aws_iam_policy_document.deploy_app[env].json
    }
  }
}

# Lambda の実行ロールが持てる権限の上限。環境のロールがこれより強いロールを作れないようにする。
# 実行ロールに新しい権限を足すときは、先にここへ足す。
data "aws_iam_policy_document" "lambda_boundary" {
  for_each = local.env_prefixes

  statement {
    sid       = "WriteOwnLogs"
    effect    = "Allow"
    actions   = ["logs:CreateLogStream", "logs:PutLogEvents"]
    resources = ["arn:aws:logs:${local.region}:${var.aws_account_id}:log-group:/aws/lambda/${each.value}-*"]
  }
}

resource "aws_iam_policy" "lambda_boundary" {
  for_each = local.env_prefixes

  name        = "${each.value}-lambda-boundary"
  description = "Permissions boundary for the Lambda execution roles of ${each.value}"
  policy      = data.aws_iam_policy_document.lambda_boundary[each.key].json
}

data "aws_iam_policy_document" "deploy_iam" {
  for_each = local.env_prefixes

  statement {
    sid    = "WriteRolesWithinBoundary"
    effect = "Allow"
    actions = [
      "iam:CreateRole",
      "iam:PutRolePolicy",
      "iam:DeleteRolePolicy",
    ]
    resources = ["arn:aws:iam::${var.aws_account_id}:role/${each.value}-*"]

    condition {
      test     = "ArnEquals"
      variable = "iam:PermissionsBoundary"
      values   = [local.lambda_boundary_arns[each.key]]
    }
  }

  statement {
    sid    = "ManageOwnRoles"
    effect = "Allow"
    actions = [
      "iam:GetRole",
      "iam:GetRolePolicy",
      "iam:ListRolePolicies",
      "iam:ListAttachedRolePolicies",
      "iam:ListInstanceProfilesForRole",
      "iam:UpdateRole",
      "iam:UpdateAssumeRolePolicy",
      "iam:TagRole",
      "iam:UntagRole",
      "iam:DeleteRole",
    ]
    resources = ["arn:aws:iam::${var.aws_account_id}:role/${each.value}-*"]
  }

  statement {
    sid       = "PassOwnRolesToLambda"
    effect    = "Allow"
    actions   = ["iam:PassRole"]
    resources = ["arn:aws:iam::${var.aws_account_id}:role/${each.value}-*"]

    condition {
      test     = "StringEquals"
      variable = "iam:PassedToService"
      values   = ["lambda.amazonaws.com"]
    }
  }
}

data "aws_iam_policy_document" "deploy_app" {
  for_each = local.env_prefixes

  statement {
    sid       = "ManageOwnFunctions"
    effect    = "Allow"
    actions   = ["lambda:*"]
    resources = ["arn:aws:lambda:${local.region}:${var.aws_account_id}:function:${each.value}-*"]
  }

  statement {
    sid    = "ManageOwnLogGroups"
    effect = "Allow"
    actions = [
      "logs:CreateLogGroup",
      "logs:DeleteLogGroup",
      "logs:PutRetentionPolicy",
      "logs:DeleteRetentionPolicy",
      "logs:ListTagsForResource",
      "logs:TagResource",
      "logs:UntagResource",
    ]
    resources = ["arn:aws:logs:${local.region}:${var.aws_account_id}:log-group:/aws/lambda/${each.value}-*"]
  }

  statement {
    sid    = "ReadSharedServices"
    effect = "Allow"
    actions = [
      "logs:DescribeLogGroups",
      "cloudfront:Get*",
      "cloudfront:List*",
      "cloudfront:CreateDistribution",
    ]
    resources = ["*"]
  }

  # API の ID は作るまで決まらないので、作る操作は絞らず、変える操作を API のタグで絞る
  statement {
    sid     = "ReadAndCreateApis"
    effect  = "Allow"
    actions = ["apigateway:GET", "apigateway:POST"]
    resources = [
      "arn:aws:apigateway:${local.region}::/apis",
      "arn:aws:apigateway:${local.region}::/apis/*",
      "arn:aws:apigateway:${local.region}::/tags/*",
    ]
  }

  statement {
    sid       = "ChangeOwnApis"
    effect    = "Allow"
    actions   = ["apigateway:PATCH", "apigateway:PUT", "apigateway:DELETE"]
    resources = ["arn:aws:apigateway:${local.region}::/apis/*"]

    dynamic "condition" {
      for_each = { service = local.service, env = each.key }
      content {
        test     = "StringEquals"
        variable = "aws:ResourceTag/${condition.key}"
        values   = [condition.value]
      }
    }
  }

  # ルートと統合にはタグを付けられない。タグの情報が渡されないときだけ許す。
  statement {
    sid     = "ChangeApiChildren"
    effect  = "Allow"
    actions = ["apigateway:PATCH", "apigateway:DELETE"]
    resources = [
      "arn:aws:apigateway:${local.region}::/apis/*/routes/*",
      "arn:aws:apigateway:${local.region}::/apis/*/integrations/*",
    ]

    dynamic "condition" {
      for_each = { service = local.service, env = each.key }
      content {
        test     = "StringEqualsIfExists"
        variable = "aws:ResourceTag/${condition.key}"
        values   = [condition.value]
      }
    }
  }

  statement {
    sid       = "TagOwnDistributions"
    effect    = "Allow"
    actions   = ["cloudfront:TagResource"]
    resources = ["arn:aws:cloudfront::${var.aws_account_id}:distribution/*"]

    dynamic "condition" {
      for_each = { service = local.service, env = each.key }
      content {
        test     = "StringEquals"
        variable = "aws:RequestTag/${condition.key}"
        values   = [condition.value]
      }
    }
  }

  statement {
    sid    = "ChangeOwnDistributions"
    effect = "Allow"
    actions = [
      "cloudfront:UpdateDistribution",
      "cloudfront:DeleteDistribution",
      "cloudfront:CreateInvalidation",
    ]
    resources = ["arn:aws:cloudfront::${var.aws_account_id}:distribution/*"]

    dynamic "condition" {
      for_each = { service = local.service, env = each.key }
      content {
        test     = "StringEquals"
        variable = "aws:ResourceTag/${condition.key}"
        values   = [condition.value]
      }
    }
  }
}
