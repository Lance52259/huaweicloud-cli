# NovaDetachInterface

This API is used to delete a NIC from an ECS based on the port ID.

- Service: ECS (ECS)
- API Version: v2
- Request: `DELETE /v2.1/{{project_id}}/servers/{{server_id}}/os-interface/{{port_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --port_id
    required    string    path    Specifies the port ID of the NIC.
    
    NOTE：
    When the ID is the same as the ECS primary NIC ID, the system will return error code 403.
  --server_id
    required    string    path    Specifies the ECS ID.
```

## Examples

```bash
hcloud ECS NovaDetachInterface --cli-profile=profileName --project_id=value --port_id=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
