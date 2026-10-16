# DeleteDataspace

This API is used to delete a data space.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/dataspaces/{{dataspace_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dataspace_id
    required    string    path    Data space ID.
  --workspace_id
    required    string    path    Workspace ID.
```

## Examples

```bash
hcloud SecMaster DeleteDataspace/v1 --cli-profile=profileName --project_id=value --dataspace_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  dataspace_id
    string    Data space ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dataspace_id": "a00106ba-bede-453c-8488-b60c70bd6aed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
