# LogoffUserSession

Logs out of a session.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/session/logoff`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp LogoffUserSession --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp LogoffUserSession --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "delay_time": 10,
    "message": "Logging out of a session.",
    "message_type": 1,
    "session_ids": [
      {}
    ],
    "title": "Logging Out of a Session",
    "transaction_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp LogoffUserSession --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
