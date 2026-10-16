# ShowFuncSnapshotState

This API is used to query snapshot status.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/functions/{{function_urn}}/snapshots/{{action}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    path    query the status of the snapshot
  --function_urn
    required    string    path    Function URN. For details, see the function model description.
```

## Examples

```bash
hcloud FunctionGraph ShowFuncSnapshotState --cli-profile=profileName --project_id=value --action=value --function_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  state
    string    Snapshot status.
  code
    string    Snapshot response code.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "message": "xxx",
  "state": "enable"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "FSS.1051",
  "error_msg": "Not found the function"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
