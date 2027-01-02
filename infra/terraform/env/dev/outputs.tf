# 公開される Actions のログに URL を出さないよう、sensitive にする
output "url" {
  description = "アプリの URL (CloudFront)"
  value       = module.app.url
  sensitive   = true
}

output "function_name" {
  description = "Lambda 関数の名前"
  value       = module.app.function_name
}

output "alias_name" {
  description = "API Gateway が呼ぶ Lambda のエイリアスの名前"
  value       = module.app.alias_name
}
