# DeleteMigrationTask

This API is used to delete data migration tasks.

- Service: DCS (DCS)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/migration-tasks/delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id_list.[N]
    required    array<string>    body    List of IDs of the migration tasks to delete.
```

## Examples

1. Run `hcloud DCS DeleteMigrationTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DCS DeleteMigrationTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "task_id_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DCS DeleteMigrationTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id_list.[N]
    array<string>    List of IDs of the migration tasks to delete.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
