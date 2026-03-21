# Terraform module — deploypilot

Skeleton module for the cloud resources deploypilot needs:

- RDS Postgres 16 (`gp3`, encrypted, private)
- A security group exposing 5432 only inside the VPC
- A DB subnet group
- An ECR repository for the container image

This is intentionally minimal — a real deployment should wire in a remote state
backend, IAM roles/policies for the workload, KMS keys, and secrets stored in
SSM or Secrets Manager rather than passed as plain variables.

## Usage

```hcl
module "deploypilot" {
  source      = "./terraform"
  environment = "dev"
  vpc_id      = "vpc-0123456789abcdef0"
  subnet_ids  = ["subnet-aaa", "subnet-bbb"]
  db_password = var.db_password
}
```

Then `terraform init && terraform plan`.
