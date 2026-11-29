terraform {
  required_providers {
    vultr = {
      source  = "vultr/vultr"
      version = "2.33.2"
    }
  }

  required_version = "1.17.2"
}


provider "vultr" {
  api_key = var.vultr_api_key
}

# create an instance - server types, region, set up key-pair for ssh 
# set up fire walls