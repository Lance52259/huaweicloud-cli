# ListBotMTimeline

Query bot request time trend in BotM

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/overviews/bot-manager/bot-request-on-timeline`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_time
    required    integer    query    End time
  --start_time
    required    integer    query    Start time
  --domain
    optional    string    query    Domain name
  --enterprise_project_id
    optional    string    query    Enterprise project ID
  --hosts
    optional    array<string>    query    Domain name
  --region
    optional    string    query    Region
  --site
    optional    string    query    Site
  --tenant_id
    optional    string    query    Tenant ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListBotMTimeline --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListBotMTimeline --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "hosts": [
      "value1"
    ],
    "region": "value",
    "site": "value",
    "start_time": 1,
    "tenant_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListBotMTimeline --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  start_time
    integer    **Definition**
    Start time of a statistical period.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  end_time
    integer    **Definition**
    End time of a statistical period.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  time_span
    integer    **Definition**
    Interval, for example, **1h** indicates every hour.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  timelines.[N].datetime
    integer    **Definition**
    Time point, for example, 2023-10-01 00:00:00.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  timelines.[N].normal_request_count
    integer    **Definition**
    Number of normal requests at the time point.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  timelines.[N].known_bot_matched_count
    integer    **Definition**
    Number of requests that match known bots at the specified time point.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  timelines.[N].transparent_matched_count
    integer    **Definition**
    Number of requests that match transparent detection at the specified time point.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  timelines.[N].behavior_matched_count
    integer    **Definition**
    Number of behavior detection requests at the specified time point.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "end_time": 1750766400000,
  "start_time": 1749578400000,
  "time_span": 21600000,
  "timelines": [
    {
      "behavior_matched_count": 0,
      "datetime": 1749578400000,
      "known_bot_matched_count": 0,
      "normal_request_count": 0,
      "transparent_matched_count": 0
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
