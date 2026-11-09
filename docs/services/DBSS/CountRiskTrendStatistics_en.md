# CountRiskTrendStatistics

This API is used to query the risk distribution statistics in a specified period.

- Service: DBSS (DBSS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/audit/{{instance_id}}/statistics/trend/risk-level`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**:
    Instance ID. The value can be obtained from the ID field of the API for querying the instance list.
    **Constraints**
    N/A
    **Range**:
    The value is subject to the value of the API for querying the instance list. The value contains 32 to 64 characters.
    **Default Value**:
    N/A
  --regenerate
    required    integer    body    Regenerate
    - 1: yes
    - 0: no
  --db_id
    optional    string    body    The database record ID.
  --time.end_time
    optional    string    body    End time
  --time.start_time
    optional    string    body    Start time
  --time.time_range
    optional    string    body    Time range.
    - HALF_HOUR: half an hour
    - HOUR: 1 hour
    - THREE_HOUR: 3 hours
    - TWELVE_HOUR: 12 hours
    - DAY: 1 day
    - WEEK: 1 week
    - MONTH: one month
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DBSS CountRiskTrendStatistics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS CountRiskTrendStatistics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "db_id": "S9M_WZgB9zc2zyuRqm-M",
    "regenerate": 1,
    "time": {
      "end_time": "2025-08-08 01:17:49",
      "start_time": "2025-08-08 01:17:49",
      "time_range": "WEEK"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DBSS CountRiskTrendStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  generate_time
    string    Created
  risk_statistics.[N].high_risk_num
    integer    Number of high risks
  risk_statistics.[N].low_risk_num
    integer    Number of Low Risks
  risk_statistics.[N].middle_risk_num
    integer    Number of medium risks
  risk_statistics.[N].no_risk_num
    integer    Number of safe items
  risk_statistics.[N].period
    string    Period
  status
    string    Alarm status.
    - FINISHED: completed
    - **RUNNING**: The instance is running.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "generate_time": null,
  "risk_statistics": [
    {
      "high_risk_num": 0,
      "low_risk_num": 0,
      "middle_risk_num": 0,
      "no_risk_num": 0,
      "period": "2025-08-19 17:03:52"
    },
    {
      "high_risk_num": 0,
      "low_risk_num": 0,
      "middle_risk_num": 0,
      "no_risk_num": 0,
      "period": "2025-08-19 18:07:44"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
