# SetSqlLimitingSwitchNew

set SQL throttling switch

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/sql-limiting/set-sql-limiting-switch`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --engine_type
    required    string    body    database engine type
  --switch_on
    required    boolean    body    switch status
```

## Examples

```bash
hcloud DAS SetSqlLimitingSwitchNew --cli-profile=profileName --project_id=value --instance_id=value --engine_type=value --switch_on=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  switch_on
    string    switch status
  retry
    boolean    whether retry is required
  error_msg
    string    error information
  status
    boolean    status
  detail_status
    string    detailed status
  fail_reason
    string    failure reason
  job_id
    string    workflow ID
  job_status
    string    workflow status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "detail_status": "string",
  "error_msg": "string",
  "fail_reason": "string",
  "job_id": "string",
  "job_status": "string",
  "retry": true,
  "status": true,
  "switch_on": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
