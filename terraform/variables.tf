variable "iam_user_name" {
  description = "the iam user whose access keys are in the github secrets"
  type        = string
}

variable "sms_sender_id" {
  description = "the sender id registered in aws end user messaging sms"
  type        = string
}

variable "sms_type" {
  description = "the default sms type, must be allowed by the sender id"
  type        = string

  validation {
    condition     = contains(["Promotional", "Transactional"], var.sms_type)
    error_message = "sms_type must be Promotional or Transactional."
  }
}
