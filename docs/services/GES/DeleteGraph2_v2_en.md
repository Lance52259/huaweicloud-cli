# DeleteGraph2

This API is used to delete a graph.

- Service: GES (GES)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/graphs/{{graph_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --graph_id
    required    string    path    Graph ID
  --delete_eip
    optional    boolean    query    delete the EIP.
  --keep_backup
    optional    boolean    query    Whether to retain the backups of a graph after it is deleted. By default, one automatic backup and two manual backups are retained. If this parameter is left empty, no backups are retained.
```

## Examples

```bash
hcloud GES DeleteGraph2/v2 --cli-profile=profileName --project_id=value --graph_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the graph deletion job. This parameter is left blank when the request fails.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "ff8080816025a0a1016025a5a2700007"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "GES.7000",
  "error_msg": "The graph does not exist or has been deleted."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
