resource "lyngbak_webhook" "deploys" {
  name         = "deploy-notifications"
  url          = "https://hooks.example.com/miget"
  event_filter = ["deploy_started", "deploy_ended", "app_crash_loop"]
  app_ids      = [lyngbak_app.web.id]
}

output "webhook_secret" {
  value     = lyngbak_webhook.deploys.secret
  sensitive = true
}
