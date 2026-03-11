# API Spec (Request/Response)

This document lists all HTTP paths from router/router.go with request/response payloads derived from handler structs.

## Response envelope (all JSON responses)

Responses are wrapped by the common response envelope. Successful responses include:

```json
{
  "code": "SUCCESS",
  "message": "SUCCESS",
  "data": {},
  "traceId": "string (optional)"
}
```

Error responses use the same envelope with `code`/`message` indicating the error and `data` omitted or null. HTTP status codes are set per handler.

---

## Health

### GET /liveness

- Request: none
- Response: health payload (version/commit)

### GET /readiness

- Request: none
- Response: readiness payload

### GET /metrics

- Request: none
- Response: Prometheus metrics text

---

## Research

### POST /api/v1/insight/research/create

Request:

```json
{
  "organizationId": "uuid",
  "productDescription": "string",
  "productObjective": "string",
  "flows": [
    {
      "flowKey": "string",
      "orderNo": 1,
      "steps": [{ "stepKey": "string", "orderNo": 1 }]
    }
  ]
}
```

Response data:

```json
{
  "insightResearchId": "uuid",
  "flows": [
    {
      "flowId": "uuid",
      "flowKey": "string",
      "orderNo": 1,
      "steps": [
        {
          "stepId": "uuid",
          "stepKey": "string",
          "orderNo": 1,
          "status": "string"
        }
      ]
    }
  ]
}
```

### POST /api/v1/insight/research/submit

Request:

```json
{
  "insightResearchId": "uuid",
  "organizationId": "uuid"
}
```

Response data:

```json
{
  "insightResearchId": "uuid",
  "status": "SUBMIT"
}
```

### POST /api/v1/insight/research/get

Request:

```json
{
  "insightResearchId": "uuid"
}
```

Response data:

```json
{
  "insightResearchId": "uuid",
  "organizationId": "uuid",
  "productDescription": "string",
  "productObjective": "string",
  "status": "string"
}
```

### POST /api/v1/insight/research/list

Request:

```json
{
  "organizationId": "uuid"
}
```

Response data:

```json
{
  "researches": [
    {
      "insightResearchId": "string",
      "organizationId": "string",
      "productDescription": "string",
      "productObjective": "string",
      "status": "string"
    }
  ]
}
```

### POST /api/v1/insight/research/save-stage

Request:

```json
{
  "insightResearchId": "uuid",
  "organizationId": "uuid",
  "newStage": "string"
}
```

Response data: empty object

---

## Persona

### POST /api/v1/insight/persona/generate-persona

Request:

```json
{
  "insightResearchID": "uuid"
}
```

Response data: empty object

### POST /api/v1/insight/persona/save-persona

Request:

```json
{
  "insightResearchID": "uuid",
  "personas": [
    {
      "description": "string",
      "goals": ["string"],
      "frustrationsPainPoints": ["string"],
      "productUsageBehaviors": ["string"]
    }
  ]
}
```

Response data: empty object

### POST /api/v1/insight/persona/list

Request:

```json
{
  "insightResearchID": "uuid"
}
```

Response data:

```json
{
  "personas": [
    {
      "personaId": "string",
      "insightResearchId": "string",
      "description": "string",
      "goals": ["string"],
      "frustrationsPainPoints": ["string"],
      "productUsageBehaviors": ["string"],
      "createdAt": "time",
      "updatedAt": "time"
    }
  ]
}
```

### POST /api/v1/insight/persona/detail

Request:

```json
{
  "personaID": "uuid",
  "insightResearchID": "uuid"
}
```

Response data:

```json
{
  "persona": {
    "personaId": "string",
    "insightResearchId": "string",
    "description": "string",
    "goals": ["string"],
    "frustrationsPainPoints": ["string"],
    "productUsageBehaviors": ["string"],
    "createdAt": "time",
    "updatedAt": "time"
  }
}
```

---

## Interview Session

### POST /api/v1/insight/interview-session/create

Request:

```json
{
  "interviewGroupID": "string",
  "personaID": "uuid",
  "insightResearchID": "uuid",
  "sampleType": "string",
  "output": {
    "personas": [
      {
        "personaName": "string",
        "status": 0,
        "personalityProfile": {
          "bigFiveScores": {
            "openness": 0,
            "conscientiousness": 0,
            "extraversion": 0,
            "agreeableness": 0,
            "neuroticism": 0
          },
          "personalityExplanation": "string"
        },
        "personaSummary": "string",
        "goals": ["string"],
        "frustrationsPainPoints": ["string"],
        "behaviors": ["string"]
      }
    ]
  }
}
```

Response data: empty object

### POST /api/v1/insight/interview-session/save

Request:

```json
{
  "interviewSessionID": "uuid",
  "interviewGroupID": "string",
  "personaID": "uuid",
  "insightResearchID": "uuid",
  "output": {
    "answer": "string",
    "reasoningSteps": ["string"],
    "reason": "string"
  }
}
```

Response data: empty object

### POST /api/v1/insight/interview-session/evaluate-completed

Request:

```json
{
  "insightResearchID": "string"
}
```

Response data:

```json
{
  "isCompleted": true
}
```

---

## Report

### POST /api/v1/insight/report/save

Request:

```json
{
  "insightResearchId": "uuid",
  "keyInsights": [
    {
      "personaId": "uuid",
      "statement": "string",
      "strategicTension": {
        "growthGoal": "string",
        "coreValue": "string",
        "resolution": "string"
      },
      "shortTermPlaning": {
        "timeFrame": "string",
        "focus": "string",
        "fromInsightToAction": ["string"],
        "suggestion": ["string"],
        "metric": ["string"],
        "limitation": ["string"],
        "ref": ["string"]
      },
      "midTermPlaning": {
        "timeFrame": "string",
        "focus": "string",
        "fromInsightToAction": ["string"],
        "suggestion": ["string"],
        "metric": ["string"],
        "limitation": ["string"],
        "ref": ["string"]
      },
      "longTermPlaning": {
        "timeFrame": "string",
        "focus": "string",
        "fromInsightToAction": ["string"],
        "suggestion": ["string"],
        "metric": ["string"],
        "limitation": ["string"],
        "ref": ["string"]
      }
    }
  ]
}
```

Response data: empty object

### POST /api/v1/insight/report/detail

Request:

```json
{
  "insightResearchId": "uuid"
}
```

Response data:

```json
{
  "insightReport": {
    "insightResearchId": "string",
    "keyInsights": [
      {
        "personaId": "string",
        "statement": "string",
        "strategicTension": {
          "growthGoal": "string",
          "coreValue": "string",
          "resolution": "string"
        },
        "shortTermPlaning": { ... },
        "midTermPlaning": { ... },
        "longTermPlaning": { ... }
      }
    ],
    "createdAt": "time",
    "updatedAt": "time"
  }
}
```
