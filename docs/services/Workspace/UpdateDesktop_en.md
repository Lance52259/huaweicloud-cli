# UpdateDesktop

Modifies a desktop attribute.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/desktops/{{desktop_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_id
    required    string    path    Desktop ID.
  --desktop.computer_name
    optional    string    body    Desktop name.
  --desktop.self_backup_management
    optional    string    body    Whether to enable the snapshot function. **0**: no; **1**: yes.
```

## Examples

```bash
hcloud Workspace UpdateDesktop --cli-profile=profileName --project_id=value --desktop_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Error code.
  error_msg
    string    Error message.
  error_detail
    string    Error details.
  encoded_authorization_message
    string    Encrypted detailed reason for rejection. You can call the API **decode-authorization-message** of STS to decrypt the reason.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
