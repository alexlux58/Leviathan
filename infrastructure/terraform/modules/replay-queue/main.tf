# Standalone lesson module, no deployment root. Send only simulation jobs here.
terraform {
  required_version = ">= 1.11.0"
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "= 6.75.0"
    }
  }
}

variable "prefix" {
  description = "Distinct name for a nonproduction replay lab."
  type        = string
  validation {
    condition     = can(regex("^[a-z][a-z0-9-]{2,39}$", var.prefix))
    error_message = "Use 3 to 40 lowercase letters, digits or hyphens starting with a letter."
  }
}

resource "aws_sqs_queue" "jobs" {
  name                       = "${var.prefix}-replay"
  fifo_queue                 = false
  sqs_managed_sse_enabled    = true
  message_retention_seconds  = 4 * 86400
  receive_wait_time_seconds  = 20
  visibility_timeout_seconds = 120
}

resource "aws_sqs_queue" "failed" {
  name                      = "${var.prefix}-replay-dlq"
  fifo_queue                = false
  sqs_managed_sse_enabled   = true
  message_retention_seconds = 14 * 86400
  redrive_allow_policy = jsonencode({
    redrivePermission = "byQueue"
    sourceQueueArns   = [aws_sqs_queue.jobs.arn]
  })
}

resource "aws_sqs_queue_redrive_policy" "jobs" {
  queue_url = aws_sqs_queue.jobs.id
  redrive_policy = jsonencode({
    deadLetterTargetArn = aws_sqs_queue.failed.arn
    maxReceiveCount     = 3
  })
}

output "job_queue_url" {
  value = aws_sqs_queue.jobs.url
}

output "dead_letter_arn" {
  value = aws_sqs_queue.failed.arn
}
