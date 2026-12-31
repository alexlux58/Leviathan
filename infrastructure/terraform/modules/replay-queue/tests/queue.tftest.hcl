# Mock computed attributes at plan time. Never connect to AWS for this test.
mock_provider "aws" {
  override_during = plan
}

override_resource {
  target          = aws_sqs_queue.jobs
  override_during = plan
  values = {
    arn = "arn:aws:sqs:us-east-2:000000000000:mock-jobs"
    id  = "https://sqs.us-east-2.amazonaws.com/000000000000/mock-jobs"
  }
}

override_resource {
  target          = aws_sqs_queue.failed
  override_during = plan
  values = {
    arn = "arn:aws:sqs:us-east-2:000000000000:mock-failed"
    id  = "https://sqs.us-east-2.amazonaws.com/000000000000/mock-failed"
  }
}

run "delivery_policy" {
  command = plan
  variables {
    prefix = "leviathan-lab"
  }
  assert {
    condition = (
      aws_sqs_queue.jobs.sqs_managed_sse_enabled &&
      aws_sqs_queue.failed.sqs_managed_sse_enabled &&
      !aws_sqs_queue.jobs.fifo_queue && !aws_sqs_queue.failed.fifo_queue &&
      aws_sqs_queue.failed.message_retention_seconds > aws_sqs_queue.jobs.message_retention_seconds &&
      aws_sqs_queue.jobs.visibility_timeout_seconds == 120
    )
    error_message = "Use encrypted standard queues with a longer retention period for failed messages."
  }
  assert {
    condition = (
      aws_sqs_queue_redrive_policy.jobs.queue_url == aws_sqs_queue.jobs.id &&
      jsondecode(aws_sqs_queue_redrive_policy.jobs.redrive_policy).maxReceiveCount == 3 &&
      jsondecode(aws_sqs_queue_redrive_policy.jobs.redrive_policy).deadLetterTargetArn == aws_sqs_queue.failed.arn &&
      jsondecode(aws_sqs_queue.failed.redrive_allow_policy).redrivePermission == "byQueue" &&
      jsondecode(aws_sqs_queue.failed.redrive_allow_policy).sourceQueueArns == [aws_sqs_queue.jobs.arn]
    )
    error_message = "Only the lab job queue should redrive here, with a three-receive budget."
  }
}

run "reject_invalid_prefix" {
  command = plan
  variables {
    prefix = "bad name"
  }
  expect_failures = [var.prefix]
}
