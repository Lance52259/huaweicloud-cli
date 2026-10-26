# ShowAiGuardRequestTimeline

Get AI Guard Request Timeline data, showing the number of detection requests and protection type distribution in different time periods.
- Supports fixed time ranges (today, yesterday, last 7 days, last 30 days) and custom time range queries
- Timeline data supports real-time granularity (aggregated by hour/minute)
- Data source: api_detection_stat structure in ES statistics logs

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/aiguard/overviews/request/timeline`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_id
    optional    string    query    **Parameter Description:**
    Application ID
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    N/A
  --detect_type
    optional    string    query    **Parameter Description:**
    Detection Content Type filter, if not specified, queries all types
    **Constraints:**
    N/A
    **Value Range:**
    - text: Text detection
    - image: Image detection
    **Default Value:**
    N/A
  --from
    optional    integer    query    **Parameter Description:**
    Start time, in millisecond timestamp format
    **Constraints:**
    N/A
    **Value Range:**
    0-9999999999999
    **Default Value:**
    N/A
  --limit
    optional    integer    query    **Parameter Description:**
    Maximum data returned per page, default is 2000, maximum limit is 2000
    **Constraints:**
    Maximum 2000
    **Value Range:**
    0-2000
    **Default Value:**
    2000
  --offset
    optional    integer    query    **Parameter Description:**
    Pagination offset, default value is 0
    **Constraints:**
    N/A
    **Value Range:**
    >=0
    **Default Value:**
    0
  --to
    optional    integer    query    **Parameter Description:**
    End time, in millisecond timestamp format, defaults to today
    **Constraints:**
    N/A
    **Value Range:**
    0-9999999999999
    **Default Value:**
    Today's timestamp
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ShowAiGuardRequestTimeline --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ShowAiGuardRequestTimeline --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "detect_type": "value",
    "from": 1,
    "limit": 1,
    "offset": 1,
    "to": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ShowAiGuardRequestTimeline --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].key
    string    Statistics metric type：
    - api_detection_requests：Detection request count
    - total_matched：Request count matching rules
  [N].timeline.[N].time
    integer    Time point (millisecond timestamp), representing statistics data for the 5 minutes ending at this time point
  [N].timeline.[N].num
    integer    Count
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "key": "api_detection_requests",
    "timeline": [
      {
        "num": 120,
        "time": 1719504000000
      }
    ]
  }
]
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
