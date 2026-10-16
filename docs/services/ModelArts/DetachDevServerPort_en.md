# DetachDevServerPort

This API is used to remove a specified NIC from a server. This API is designed for scenarios such as hardware maintenance, resource reclamation, or network configuration adjustments, allowing you to detach NIC devices that are no longer in use. To use this API, the target NIC must be correctly installed and operable, and you must have system administrator permissions. Once the detachment is complete, the NIC will be removed from the server configuration, and associated drivers and network parameters will be cleared. If the target NIC does not exist, you have insufficient permissions, or the server is in a state that prevents detachment, the API will return a corresponding error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/dev-servers/{{id}}/detach-ports/{{port_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Definition**: Lite Server instance ID.
    **Constraints**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$.
    **Range**: 1 to 64 characters.
    **Default Value**: N/A.
  --port_id
    required    string    path    **Definition**: ID of the NIC to be detached.
    **Constraints**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[.89ab][0-9a-f]{3}-[0-9a-f]{12}$.
    **Range**: 1 to 64 characters
    **Default Value**: N/A.
```

## Examples

```bash
hcloud ModelArts DetachDevServerPort --cli-profile=profileName --project_id=value --id=value --port_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  port_id
    string    **Definition**: ID of the NIC to be detached.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "port_id": "38cf274a-98f9-4f6f-b622-5ed0e4a3db54"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
