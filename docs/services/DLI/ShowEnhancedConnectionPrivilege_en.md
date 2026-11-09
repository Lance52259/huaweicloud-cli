# ShowEnhancedConnectionPrivilege

This API is used to query the authorization about an enhanced datasource connection.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v2.0/{{project_id}}/datasource/enhanced-connections/{{connection_id}}/privileges`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    ID of an enhanced datasource connection.
```

## Examples

```bash
hcloud DLI ShowEnhancedConnectionPrivilege --cli-profile=profileName --project_id=value --connection_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  connection_id
    string    Enhanced datasource connection ID, which is used to identify the UUID of a datasource connection.
  is_success
    boolean    Whether the request is successfully executed. Value true indicates that the request is executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
  privileges.[N].applicant_project_id
    string    ID of the authorized project.
  privileges.[N].object
    string    Object information for authorization.
  privileges.[N].privileges.[N]
    array<string>    Authorization operation information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "connection_id": "503fc86a-5e60-4349-92c2-7e399404fa8a",
  "is_success": true,
  "message": "",
  "privileges": [
    {
      "applicant_project_id": "330e068af1334c9782f4226acc00a2e2",
      "object": "edsconnections.503fc86a-5e60-4349-92c2-7e399404fa8a",
      "privileges": [
        "BIND_QUEUE"
      ]
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.0001",
  "error_msg": "Connection 503fc86a-5e60-4349-92c2-7e399404fa8a is not exist."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
