variable "name_prefix" {
  description = "リソース名の先頭に付ける名前 (family-video-dev など)。環境のロールの権限は、この名前で絞っている"
  type        = string
}

variable "lambda_zip_path" {
  description = "Lambda を最初に作るときに使う zip のパス。2 回目以降のコードは deploy.yml が更新する"
  type        = string
}

variable "lambda_permissions_boundary_arn" {
  description = "Lambda の実行ロールに付ける permissions boundary の ARN (bootstrap で作る)"
  type        = string
}

variable "lambda_reserved_concurrency" {
  description = "Lambda の予約同時実行数"
  type        = number
}

variable "throttling_rate_limit" {
  description = "API 全体で 1 秒あたりに受け付けるリクエスト数"
  type        = number
}

variable "throttling_burst_limit" {
  description = "API 全体で一度に受け付けるリクエスト数の上限"
  type        = number
}

variable "allowed_countries" {
  description = "CloudFront でアクセスを許す国のコード。空なら地域制限をかけない"
  type        = list(string)
}
