# CollectPositionAsync

This API is used to collect database position information.

- Service: DRS (DRS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/jobs/{{job_id}}/collect-db-position`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
  --reset_position_time
    required    string    body    Position in time to be set, in UTC time format. Example: 2023-09-19T07:00:00Z
```

## Examples

```bash
hcloud DRS CollectPositionAsync/v5 --cli-profile=profileName --project_id=value --job_id=value --reset_position_time=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  id
    string    Query result ID.
  status
    string    Query status.
    pending: being processed.
    failed: failed.
    success: successful.
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "id": "0eacda0b-9422-4535-8b62-537d1833638b",
  "job_id": "c7debc9c-8e09-4a5d-8dd6-cc44f78jb20r",
  "status": "pending"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Job does not exist, please check job id."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
