# ShowShipperParam

This API is used to query parameters.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/shippers/params/{{param_type}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --param_type
    required    string    path    Parameter type.
  --workspace_id
    required    string    path    Workspace ID.
  --param
    optional    string    query    The value is determined by **param**. The value is the ID of the level-1 menu of the type, for example, **lts_group_id** is a string of IDs.
```

## Examples

```bash
hcloud SecMaster ShowShipperParam/v1 --cli-profile=profileName --project_id=value --param_type=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    integer    Error code. The value 0 indicates a success. Other values indicate an error.
  msg
    string    Returned status information, which describes the result of the current request.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
