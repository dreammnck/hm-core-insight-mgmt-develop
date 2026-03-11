# HM Core Insight Mgmt

## Purpose
Service for managing insight research workflows, personas, interview sessions, and reports.

## Tech Stack
- Go (Gin)
- Google Cloud Firestore
- Docker (local run)

## Project Structure
- app/ — application modules (handler + access)
  - interview-group/
  - interview-session/
  - persona/
  - report/
  - research/
- config/ — configuration loader
- router/ — routes and dependency wiring
- main.go — entry point

## Setup
### Prerequisites
- Go 1.23+
- Docker (for `make run`)
- Access to private module registry (GOPRIVATE)

### Environment
Copy and fill env file:

- .env.template → .env

Key variables:
- PORT
- ACCESS_CONTROL_ALLOW_ORIGIN
- REF_ID_HEADER_KEY
- LOG_LEVEL
- LOG_MASKING_ENABLE
- GCP_PROJECT_ID
- GCP_CREDENTIALS_JSON
- GCP_FIRESTORE_DATABASE_ID
- GCP_FIRESTORE_CONNECT_TIMEOUT
- AGENT_WORKFLOW_BASE_URL

## Common Commands
- make setup — install tools and hooks
- make test — run tests
- make lint — run lint fixes
- make docker — build image
- make run — run container (requires `make docker`)
- make openapi — serve swagger

## Routes (high level)
Health:
- GET /liveness
- GET /readiness
- GET /metrics

API groups (see router/router.go for full list):
- /api/v1/insight/research
- /api/v1/insight/persona
- /api/v1/insight/interview-session
- /api/v1/insight/report

## Conventions
- Keep business logic inside app/<module>/
- Use access/ for storage and external client abstractions
- Prefer small handlers and delegate logic to access layer
- Use interface compliance assertions: `var _ Interface = (*impl)(nil)`

## Testing
Run all tests:
- make test

## Contribution Notes
- Keep changes scoped to a module
- Update tests alongside handler/storage changes
- Follow existing JSON field names and Firestore tags
