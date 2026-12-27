# Botnoi Backend Onboarding

My practice work for the Botnoi backend internship (Go + Python templates).

**Status:** 11 of 14 templates done. The 3 AWS templates (S3, SQS) run locally on LocalStack (in progress).

- **Name:** Aung Myo (Aizen)
- **Role:** Backend Developer Intern, iBot Noi Co., Ltd.
- **Week:** 1 (14–18 Dec 2026)

## Templates

| # | Template | What it covers |
|---|----------|----------------|
| 1 | practice-merging | Git branch, merge, fixing a merge conflict |
| 2 | go-fiber-template | Go Fiber REST API with MongoDB (user CRUD) |
| 3 | go-template-full | Fuller Fiber template: MongoDB, Redis, JWT, S3, API docs |
| 4 | go-mongo-redis | Caching with Redis vs reading from MongoDB |
| 5 | go-fiber-swagger | Swagger API docs page |
| 6 | go-fiber-unittest | Unit tests for a Fiber app |
| 7 | go-unit-tester | Writing and running Go unit tests |
| 8 | go_sse_fiber | Server-Sent Events (live updates in the browser) |
| 9 | go-fiber-aws-s3 | Uploading files to AWS S3 (on LocalStack) |
| 10 | go_aws_sqs | Message queue: producer sends, consumer saves to MongoDB (on LocalStack) |
| 11 | podman-template | Running apps in containers with Podman |
| 12 | locust-template | Load testing with Locust |
| 13 | python-fastapi-crud | Python FastAPI CRUD API |
| 14 | python-upload-to-S3 | Python file upload to S3 (on LocalStack) |

## How to run (Go templates)

```bash
cd <template-folder>
cp .env.example .env   # or create .env, then fill in your own values
go mod tidy
go run .
```

`.env` files are not in this repo because they contain passwords and keys.

## AWS templates on LocalStack

The 3 AWS templates run against **LocalStack** (fake AWS on my PC, in Podman) instead of real AWS keys.

1. Run `.\localstack-setup.ps1`: it starts LocalStack on `http://localhost:4566` and creates the `botnoi-practice` bucket and `botnoi-practice.fifo` queue.
2. Copy each template's `.env.example` to `.env` (dummy keys `test` / `test`).
3. The code uses LocalStack when `AWS_ENDPOINT` (or `S3_ENDPOINT` in Python) is set, and real AWS when it's empty.

## API testing

`postman/go-template-full.postman_collection.json` has the requests I used:
add user, list users, get user, update user, delete user, check IP.
Import it in Postman (File → Import). Base URL: `http://localhost:1818`.

## What I learned

- Project layers in Go: route → gateway → service → repository
- Connecting to MongoDB Atlas and Redis Cloud with `.env` settings
- Testing APIs with Postman and checking data in DbGate
- Writing unit tests, Swagger docs, SSE, containers, queues and load tests
- Git branching and fixing merge conflicts

## Results

- **go-mongo-redis:** reading users from MongoDB took **286 ms**, from Redis **118 ms** (Redis about 2.4x faster)
- **locust-template (load test on go-mongo-redis):** 50 users, 0 failures. Median response: MongoDB **79 ms**, Redis **38 ms** (about 2x faster). About 31 requests/second in total.

## Notes

- locust-template: the original `locust.py` targets a Botnoi coupon service that isn't available locally, so I wrote `my_locust.py` to load-test my go-mongo-redis app instead.
- go-fiber-unittest: the build failed because go-unit-tester was an old version (4 parameters); updated it to v1.2.1.
- practice-merging: made feature-a and feature-b change the same line, merged both into `hello-world`, and resolved the conflict by hand (commit `7f19848`).
- python-fastapi-crud: `requirements.txt` was missing `python-dotenv`, so I installed it.
- Fixed MongoDB `invalid userinfo` error: the URI still had the `<db_password>` placeholder.
- go-mongo-redis: the original code ignored the Redis URL parse error and crashed with a nil pointer. I added error handling in `domain/datasources/redis.go` so it shows the real problem.
