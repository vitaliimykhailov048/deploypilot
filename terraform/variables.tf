variable "project" {
  description = "Project name, used as a prefix for created resources."
  type        = string
  default     = "deploypilot"
}

variable "environment" {
  description = "Logical environment (dev / stage / prod)."
  type        = string
  default     = "dev"
}

variable "region" {
  description = "AWS region."
  type        = string
  default     = "eu-central-1"
}

variable "vpc_id" {
  description = "VPC where the database will live."
  type        = string
}

variable "subnet_ids" {
  description = "Subnets for the DB subnet group."
  type        = list(string)
}

variable "db_username" {
  description = "Master DB username."
  type        = string
  default     = "deploypilot"
}

variable "db_password" {
  description = "Master DB password (use a secret store in real envs)."
  type        = string
  sensitive   = true
}

variable "db_instance_class" {
  description = "RDS instance size."
  type        = string
  default     = "db.t4g.micro"
}

variable "db_allocated_storage" {
  description = "Allocated storage in GiB."
  type        = number
  default     = 20
}

variable "tags" {
  description = "Extra tags to apply to all resources."
  type        = map(string)
  default     = {}
}
