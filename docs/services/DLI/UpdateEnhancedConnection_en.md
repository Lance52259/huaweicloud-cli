# UpdateEnhancedConnection

This API is used to modify the host information specified in an enhanced datasource connection. Only full overwriting is supported.

- Service: DLI (DLI)
- API Version: v1
- Request: `PUT /v2.0/{{project_id}}/datasource/enhanced-connections/{{connection_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID, which is the UUID of a datasource connection.
  --hosts.[N].ip
    optional    string    body    IPv4 address of the host.
  --hosts.[N].name
    optional    string    body    User-defined host name. The value can consist of 128 characters, including digits, letters, underscores (_), hyphens (-), and periods (.). It must start with a letter.
```

## Examples

```bash
hcloud DLI UpdateEnhancedConnection --cli-profile=profileName --project_id=value --connection_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
