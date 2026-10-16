# ShowSqlLimitJobInfo

This API is used to query information about the SQL statement concurrency control task with a specified ID.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/sql-limit/job`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    -
  --job_id
    required    string    query    ID of the SQL statement concurrency control task
```

## Examples

```bash
hcloud DAS ShowSqlLimitJobInfo --cli-profile=profileName --project_id=value --instance_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID
  job_status
    string    Task status
  fail_reason
    string    Failure cause
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "fail_reason": "",
  "job_id": "15535",
  "job_status": "COMPLETED"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
