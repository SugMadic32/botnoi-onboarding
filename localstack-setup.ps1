# Starts LocalStack in Podman and creates the S3 bucket + SQS queue used by the 3 AWS templates.
# Run from any folder:  .\localstack-setup.ps1
$ErrorActionPreference = "Stop"

podman machine start 2>$null

# Start LocalStack (only S3 and SQS) on port 4566
$running = podman ps --filter "name=localstack" --format "{{.Names}}"
if (-not $running) {
    podman rm -f localstack 2>$null | Out-Null
    podman run -d --name localstack -p 4566:4566 -e SERVICES=s3,sqs docker.io/localstack/localstack:3
    Write-Host "Waiting for LocalStack to start..."
    Start-Sleep -Seconds 15
}

# Create the bucket and the FIFO queue (the producer uses MessageGroupId, so the queue must be FIFO)
podman exec localstack awslocal s3 mb s3://botnoi-practice
podman exec localstack awslocal sqs create-queue --queue-name botnoi-practice.fifo --attributes FifoQueue=true,ContentBasedDeduplication=true

Write-Host ""
Write-Host "LocalStack is ready at http://localhost:4566" -ForegroundColor Green
podman exec localstack awslocal s3 ls
podman exec localstack awslocal sqs list-queues
