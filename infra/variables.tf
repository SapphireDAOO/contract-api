variable "instance_name" {
  description = "Name and hostname of the Vultr instance"
  type        = string
  default     = "test-server"
}

variable "region" {
  description = "Region where the instance is deployed"
  type        = string
  default     = "ams"
}

variable "instance_plan" {
  description = "Compute plan for the Vultr instance"
  type        = string
  default     = "vc2-2c-2gb"
}

variable "os_id" {
  description = "Operating system ID"
  type        = number
  default     = 2284
}

variable "ssh_public_key_path" {
  description = "Path to the public SSH key installed on the instance"
  type        = string
  default     = "~/.ssh/test-instance.pub"
}


variable "ssh_allowed_ip" {
  description = "IPv4 address allowed to connect over SSH"
  type        = string
}

variable "vultr_api_key" {
  description = "Vultr API key"
  type        = string
  sensitive   = true
}
