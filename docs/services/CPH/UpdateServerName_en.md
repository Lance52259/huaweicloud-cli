# UpdateServerName

This API is to modify the name of a cloud phone server based on its ID.

- Service: CPH (CPH)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/cloud-phone/servers/{{server_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the unique identifier of the cloud phone server.
  --server_name
    required    string    body    Specifies the cloud phone server name, which can contain a maximum of 60 characters, including letters, digits, hyphens (-), and underscores (_).
```

## Examples

```bash
hcloud CPH UpdateServerName --cli-profile=profileName --project_id=value --server_id=value --server_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID, which is unique.
  error_msg
    string    Specifies the error message returned for the task.
  error_code
    string    Specifies the task error code.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "135d898e69344a13925a0899e1a4ac53"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
