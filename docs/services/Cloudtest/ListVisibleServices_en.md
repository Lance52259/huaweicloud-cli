# ListVisibleServices

List visible services for the current tenant

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `GET /v4/{{project_uuid}}/visible-services`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_uuid
    required    string    path    Project ID
```

## Examples

```bash
hcloud Cloudtest ListVisibleServices --cli-profile=profileName --project_uuid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    External, success|error; internal, ok|failed
  result.value.[N].name
    string    Third-Party Service Name
  result.value.[N].type
    integer    Third-Party Service Type
  result.value.[N].execute_type
    integer    Third-party service execution mode (0, common TestHub; 1, Octopus TestHub)
  error.code
    string    Error code of a service failure.
  error.reason
    string    Business failure message
  request_id
    string    The value is transferred by the interface invoking party. You are advised to use the UUID to ensure the uniqueness of the request.
  server_address
    string    This attribute is available only for internal interfaces.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "request_id": "string",
  "result": {
    "value": [
      {
        "execute_type": 0,
        "name": "Performance automation",
        "type": 11
      }
    ]
  },
  "server_address": "string",
  "status": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
