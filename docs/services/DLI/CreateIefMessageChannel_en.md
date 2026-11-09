# CreateIefMessageChannel

This API is used to create an IEF message channel.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1/{{project_id}}/edgesrv/message-channel`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is successful.
  message
    string    Return information.
```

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
