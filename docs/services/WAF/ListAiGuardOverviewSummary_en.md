# ListAiGuardOverviewSummary

Get the access data and protection statistics of all apps in a specified project, and return the complete overview data.
- Time parameters: from/to are timestamps (milliseconds), required
- Time range limit: query time range cannot exceed 1 month
- Data source: api_detection_stat structure in ES statistics logs


- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/aiguard/overview/summary`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --from
    required    integer    query    **Parameter Description:**
    Start timestamp (milliseconds), required. Time range cannot exceed 1 month
    **Constraints:**
    Required
    **Value Range:**
    N/A
    **Default Value:**
    N/A
  --to
    required    integer    query    **Parameter Description:**
    End timestamp (milliseconds), required. Time range cannot exceed 1 month
    **Constraints:**
    Required
    **Value Range:**
    N/A
    **Default Value:**
    N/A
```

## Examples

```bash
hcloud WAF ListAiGuardOverviewSummary --cli-profile=profileName --project_id=value --from=1 --to=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Data count
  items.[N].project_id
    string    Project ID
  items.[N].text_request_count
    integer    User input request count
  items.[N].image_request_count
    integer    User output request count
  items.[N].access_type_stats.[N].access_type
    string    Access type (api/waf)
  items.[N].access_type_stats.[N].text_request_count
    integer    User input request count
  items.[N].access_type_stats.[N].image_request_count
    integer    User output request count
  items.[N].category_stats.[N].category_type
    string    Protection type
  items.[N].category_stats.[N].total_count
    integer    Cumulative detection count
  items.[N].category_stats.[N].risk_count
    integer    Detected risk count
  items.[N].action_stats.[N].action_type
    string    Disposal action type
  items.[N].action_stats.[N].count
    integer    Count
  items.[N].time_range.from
    integer    Start timestamp (milliseconds)
  items.[N].time_range.to
    integer    End timestamp (milliseconds)
  items.[N].active_app_count
    integer    Count of enabled AI applications
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "access_type_stats": [
        {
          "access_type": "api",
          "image_request_count": 100,
          "text_request_count": 80
        },
        {
          "access_type": "waf",
          "image_request_count": 35,
          "text_request_count": 20
        }
      ],
      "action_stats": [
        {
          "action_type": "ALLOW",
          "count": 100
        },
        {
          "action_type": "BLOCK",
          "count": 20
        },
        {
          "action_type": "OBSERVE",
          "count": 100
        },
        {
          "action_type": "MASK",
          "count": 10
        },
        {
          "action_type": "SAFE_ANSWER",
          "count": 5
        }
      ],
      "category_stats": [
        {
          "category_type": "CONTENT_COMPLIANCE",
          "risk_count": 15,
          "total_count": 20
        },
        {
          "category_type": "PROMPT_INJECTION",
          "risk_count": 15,
          "total_count": 20
        },
        {
          "category_type": "SENSITIVE_CONTENT",
          "risk_count": 0,
          "total_count": 0
        },
        {
          "category_type": "ABUSE",
          "risk_count": 30,
          "total_count": 200
        },
        {
          "category_type": "TOPIC",
          "risk_count": 10,
          "total_count": 50
        }
      ],
      "image_request_count": 135,
      "project_id": "project_id_23456",
      "text_request_count": 100,
      "time_range": {
        "from": 1779494400000,
        "to": 1780185599000
      }
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 429)

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
