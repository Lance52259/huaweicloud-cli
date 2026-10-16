# CreateIefMessageChannel

This API is used to create an IEF message channel.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1/{{project_id}}/edgesrv/message-channel`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --node_id
    required    string    body    ID of the edge node specified for creating an IEF message channel. The value is in UUID format.
```

## Examples

```bash
hcloud DLI CreateIefMessageChannel --cli-profile=profileName --project_id=value --node_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": "true",
  "message": "The IEF message channel is created."
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.10001",
  "error_msg": "The edge node cannot be found."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
