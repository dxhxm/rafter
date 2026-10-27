variable "name" {
  description = "Name of the ECR repository."
  type        = string

  validation {
    condition     = can(regex("^[a-z0-9]+([._-][a-z0-9]+)*(/[a-z0-9]+([._-][a-z0-9]+)*)*$", var.name))
    error_message = "Use lowercase letters, numbers and the separators . _ - (and / for namespaces)."
  }
}

variable "image_tag_mutability" {
  description = "IMMUTABLE means a tag can never be overwritten, so a tag always points to the same image."
  type        = string
  default     = "IMMUTABLE"

  validation {
    condition     = contains(["MUTABLE", "IMMUTABLE"], var.image_tag_mutability)
    error_message = "image_tag_mutability must be MUTABLE or IMMUTABLE."
  }
}

variable "force_delete" {
  description = "If true, terraform destroy also deletes the repository when it still contains images."
  type        = bool
  default     = false
}

variable "untagged_expiry_days" {
  description = "Delete untagged images this many days after they were pushed."
  type        = number
  default     = 7

  validation {
    condition     = var.untagged_expiry_days >= 1
    error_message = "untagged_expiry_days must be at least 1."
  }
}

variable "max_image_count" {
  description = "Keep at most this many images; the oldest are deleted first."
  type        = number
  default     = 20

  validation {
    condition     = var.max_image_count >= 1
    error_message = "max_image_count must be at least 1."
  }
}