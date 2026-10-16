# CountSessionStatistics

This API is used to query the session statistics in a specified period.

- Service: DBSS (DBSS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/audit/{{instance_id}}/statistics/trend/session`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud DBSS CountSessionStatistics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS CountSessionStatistics --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "db_id": "value",
    "regenerate": 1,
    "time": {
      "end_time": "value",
      "start_time": "value",
      "time_range": "value"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DBSS CountSessionStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  generate_time
    string    Created
  session_statistics.[N].active_session_num
    integer    Number of active sessions
  session_statistics.[N].fail_session_num
    integer    Number of failed sessions
  session_statistics.[N].new_session_num
    integer    Number of new sessions
  session_statistics.[N].period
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
  "generate_time": "2025-08-20 07:58:58",
  "session_statistics": [
    {
      "active_session_num": 0,
      "fail_session_num": 0,
      "new_session_num": 0,
      "period": "2025-08-19 17:03:52"
    },
    {
      "active_session_num": 0,
      "fail_session_num": 0,
      "new_session_num": 0,
      "period": "2025-08-19 18:07:44"
    }
  ],
  "status": "finished"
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
