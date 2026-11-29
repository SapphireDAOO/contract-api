terraform {
  required_providers {
    vultr = {
      source  = "vultr/vultr"
      version = "~> 2.33"
    }
  }

  required_version = "~> 1.17"
}


provider "vultr" {
  api_key = var.vultr_api_key
}
