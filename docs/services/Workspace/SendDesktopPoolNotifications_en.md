# SendDesktopPoolNotifications

The administrator sends a notification to a desktop.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktop-pools/{{pool_id}}/notifications`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_id
    required    string    path    Specifies the desktop pool ID.
  --notifications
    required    string    body    Notification content.
```

## Examples

```bash
hcloud Workspace SendDesktopPoolNotifications --cli-profile=profileName --project_id=value --pool_id=value --notifications=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the task for sending messages to a desktop.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "00298bb0-104a-4467-9b15-876c6fb7a99f"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
