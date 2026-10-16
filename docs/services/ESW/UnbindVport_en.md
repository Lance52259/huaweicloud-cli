# UnbindVport

This API is used to unbind a virtual IP address from a Layer 2 connection.

- Service: ESW (ESW)
- API Version: v3
- Request: `POST /v3/{{project_id}}/l2cg/connections/{{connection_id}}/vports/unbind`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    - **Definition**: ID of a Layer 2 connection.
    - **Constraints**: The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  --vport.id
    required    string    body    - **Definition**: Unique ID of the virtual IP address.
    - **Constraints**: The value must be the ID of a resource that can be operated by the current tenant.
    - **Range**: N/A
    - **Default value**: N/A
```

## Examples

```bash
hcloud ESW UnbindVport --cli-profile=profileName --project_id=value --connection_id=value --vport.id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
