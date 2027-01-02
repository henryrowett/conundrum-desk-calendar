terraform {
  required_version = ">= 1.11"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
  }

  # state is kept in s3 rather than the repo as the repo is public.
  # the bucket needs creating once before `terraform init`, see README.
  backend "s3" {
    bucket       = "countdown-desk-calendar-tfstate"
    key          = "countdown.tfstate"
    region       = "eu-west-2"
    encrypt      = true
    use_lockfile = true
  }
}

provider "aws" {
  region = "eu-west-2"

  # refuse to run against any other account, e.g. if the wrong
  # aws profile is active
  allowed_account_ids = ["048267503276"]
}

data "aws_caller_identity" "current" {}

# the existing user whose access keys are in the github secrets.
# its access keys aren't managed here so the secret stays out of state.
import {
  to = aws_iam_user.countdown
  id = var.iam_user_name
}

resource "aws_iam_user" "countdown" {
  name = var.iam_user_name

  lifecycle {
    prevent_destroy = true
    # aws stores access key descriptions as tags on the user
    ignore_changes = [tags]
  }
}

resource "aws_iam_user_policy" "send" {
  name = "countdown-send"
  user = aws_iam_user.countdown.name

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        # publishing directly to a phone number has no resource arn
        Sid      = "SendSMS"
        Effect   = "Allow"
        Action   = "sns:Publish"
        Resource = "*"
      },
      {
        Sid      = "SendWhatsApp"
        Effect   = "Allow"
        Action   = "social-messaging:SendWhatsAppMessage"
        Resource = "*"
      },
    ]
  })
}

# terraform is the only source of the user's permissions: any other
# inline or attached policy, e.g. one added in the console, is removed
resource "aws_iam_user_policies_exclusive" "countdown" {
  user_name    = aws_iam_user.countdown.name
  policy_names = [aws_iam_user_policy.send.name]
}

resource "aws_iam_user_policy_attachments_exclusive" "countdown" {
  user_name   = aws_iam_user.countdown.name
  policy_arns = []
}

resource "aws_sns_sms_preferences" "sms" {
  default_sender_id = var.sms_sender_id
  default_sms_type  = var.sms_type
  # logs sms delivery status to cloudwatch, the role was created by the console
  delivery_status_iam_role_arn = "arn:aws:iam::${data.aws_caller_identity.current.account_id}:role/SNSSuccessFeedback"
}

# whatsapp delivery events (sent, delivered, failed) are published here.
# the topic is attached to the whatsapp business account in the console.
resource "aws_sns_topic" "whatsapp_events" {
  name         = "countdown-whatsapp"
  display_name = "COUNTDOWN"
}

resource "aws_sns_topic_policy" "whatsapp_events" {
  arn = aws_sns_topic.whatsapp_events.arn

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Sid       = "AllowEndUserMessagingSocial"
        Effect    = "Allow"
        Principal = { Service = "social-messaging.amazonaws.com" }
        Action    = "sns:Publish"
        Resource  = aws_sns_topic.whatsapp_events.arn
        Condition = {
          StringEquals = { "aws:SourceAccount" = data.aws_caller_identity.current.account_id }
        }
      },
    ]
  })
}

output "whatsapp_events_topic_arn" {
  description = "set this as the event destination of the whatsapp business account"
  value       = aws_sns_topic.whatsapp_events.arn
}
