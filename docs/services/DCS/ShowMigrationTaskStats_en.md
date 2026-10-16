# ShowMigrationTaskStats

This API is used to query progress details about an online migration task.

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/migration-task/{{task_id}}/stats`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    Task ID.
```

## Examples

```bash
hcloud DCS ShowMigrationTaskStats --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  full_migration_progress
    string    Percentage of the full migration progress.
  offset
    string    Incremental migration offset.
  source_dbsize
    string    Number of keys in the source Redis.
  target_dbsize
    string    Number of keys in the target Redis.
  target_input_kbps
    string    Key write traffic of the target Redis, in KB/s.
  target_ops
    string    Number of concurrent operations per second on the target Redis.
  is_migrating
    boolean    Whether the migration task is in progress.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "full_migration_progress": 100,
  "is_migrating": true,
  "offset": 100,
  "source_dbsize": 531221,
  "target_dbsize": 531211,
  "target_input_kbps": 50,
  "target_ops": 5300
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DCS.4133",
  "error_msg": "Instance job is not found."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
