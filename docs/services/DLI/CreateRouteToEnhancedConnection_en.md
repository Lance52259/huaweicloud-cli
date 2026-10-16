# CreateRouteToEnhancedConnection

This API is used to create a cross-source route.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v3/{{project_id}}/datasource/enhanced-connections/{{connection_id}}/routes`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID, which is used to identify the UUID of the cross-source connection.
  --cidr
    required    string    body    Routed network segment range
  --name
    required    string    body    Route name. The value contains 1 to 64 characters.
```

## Examples

```bash
hcloud DLI CreateRouteToEnhancedConnection --cli-profile=profileName --project_id=value --connection_id=value --cidr=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
