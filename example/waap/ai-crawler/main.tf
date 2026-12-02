terraform {
  required_providers {
    cdnetworks = {
      source = "registry.terraform.io/cdnetworks-api/cdnetworks"
    }
  }
}

provider "cdnetworks" {
  secret_id  = "my-secret-id"
  secret_key = "my-secret-key"
}

resource "cdnetworks_waap_ai_crawler" "demo" {
  domain = "www.example.com"
  enable = "ON"

  bot_action {
    bot_name = "GPTBot"
    action   = "BLOCK"
  }
}

data "cdnetworks_waap_ai_crawlers" "demo" {
  domain = "www.example.com"
}

data "cdnetworks_waap_ai_crawler_status" "demo" {
  domain = "www.example.com"
}
