# CreateObjectLevelCompareJob

This API is used to create an object-level comparison task.

- Service: DRS (DRS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/jobs/{{job_id}}/object/compare`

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
  --compare_task_num
    optional    integer    body    Number of comparison task threads. This parameter is supported only for tasks of cloudDataGuard-cassandra and cloudDataGuard-gausscassandra-to-gausscassandra.
```

## Examples

```bash
hcloud DRS CreateObjectLevelCompareJob/v3 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  
    object    Missing response body.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000024",
  "error_msg": "Another operation is being performed on the migration task or the migration task is abnormal."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
