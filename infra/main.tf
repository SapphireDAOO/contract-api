resource "vultr_instance" "app" {
  hostname    = var.instance_name
  label       = var.instance_name
  region      = var.region
  plan        = var.instance_plan
  enable_ipv6 = false

  os_id = var.os_id

  ssh_key_ids = [vultr_ssh_key.ssh_key.id]

  firewall_group_id = vultr_firewall_group.firewall_group.id
}


locals {
  firewall_rules = {
    http  = "80"
    https = "443"
    app   = "8080"
    ssh   = "22"

  }
}

resource "vultr_ssh_key" "ssh_key" {
  name    = "${var.instance_name}-ssh-key"
  ssh_key = file(var.ssh_public_key_path)
}

resource "vultr_startup_script" "start_script" {
  name   = "Install docker"
  script = filebase64("${path.module}/script/install-docker.sh")
}

resource "vultr_firewall_group" "firewall_group" {
  description = "${var.instance_name} firewall group"
}


resource "vultr_firewall_rule" "rules" {
  for_each          = local.firewall_rules
  firewall_group_id = vultr_firewall_group.firewall_group.id

  protocol    = "tcp"
  ip_type     = "v4"
  subnet      = "0.0.0.0"
  subnet_size = 0
  port        = each.value
}
