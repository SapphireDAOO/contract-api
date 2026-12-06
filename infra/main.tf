resource "vultr_instance" "app" {
  hostname        = var.instance_name
  label           = var.instance_name
  region          = var.region
  plan            = var.instance_plan
  enable_ipv6     = false
  ddos_protection = true

  os_id = var.os_id

  ssh_key_ids = [vultr_ssh_key.ssh_key.id]

  firewall_group_id = vultr_firewall_group.firewall_group.id

  script_id = vultr_startup_script.start_script.id

  lifecycle {
    ignore_changes = [script_id]
  }
}


locals {
  firewall_rules = {
    http  = { port = "80", subnet = "0.0.0.0", subnet_size = 0 }
    https = { port = "443", subnet = "0.0.0.0", subnet_size = 0 }
    ssh   = { port = "22", subnet = var.ssh_allowed_ip, subnet_size = 32 }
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
  subnet      = each.value.subnet
  subnet_size = each.value.subnet_size
  port        = each.value.port
}
