output "url" {
  description = "アプリの URL (CloudFront)"
  value       = "https://${aws_cloudfront_distribution.app.domain_name}"
}

output "function_name" {
  description = "Lambda 関数の名前"
  value       = aws_lambda_function.app.function_name
}

output "alias_name" {
  description = "API Gateway が呼ぶ Lambda のエイリアスの名前"
  value       = aws_lambda_alias.live.name
}
