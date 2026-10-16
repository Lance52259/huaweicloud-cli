# LogoffUserSession

Logs out of a session.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/session/logoff`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --delay_time
    required    integer    body    Delay for logging out of a session.
  --message_type
    required    integer    body    Level of the client pop-up window, indicating the severity (such as info, warning, and error) when the message is sent to the session. Value: **0** indicates info, **1** indicates warn, and **2** indicates serious.
  --session_ids.[N]
    required    array<string>    body    Session IDs.
  --message
    optional    string    body    Client pop-up window content.
  --title
    optional    string    body    Title of the pop-up window.
  --transaction_id
    optional    string    body    Transaction ID, which is used for locating and tracing client logs.
```

## Examples

1. Run `hcloud WorkspaceApp LogoffUserSession --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp LogoffUserSession --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "delay_time": 1,
    "message": "value",
    "message_type": 1,
    "session_ids": [
      {}
    ],
    "title": "value",
    "transaction_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp LogoffUserSession --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
