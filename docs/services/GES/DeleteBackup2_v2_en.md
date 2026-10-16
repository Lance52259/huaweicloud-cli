# DeleteBackup2

This API is used to delete a backup.

- Service: GES (GES)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/graphs/{{graph_id}}/backups/{{backup_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --backup_id
    required    string    path    Graph backup ID
  --graph_id
    required    string    path    Graph ID
```

## Examples

```bash
hcloud GES DeleteBackup2/v2 --cli-profile=profileName --project_id=value --backup_id=value --graph_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  {*}
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "GES.0001",
  "error_msg": "Parameter error!"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
