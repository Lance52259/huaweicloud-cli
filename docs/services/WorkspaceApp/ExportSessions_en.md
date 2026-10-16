# ExportSessions

Exports the user session list.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/session/list-sessions/export`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_server_group_id
    optional    string    body    Application streaming server group ID.
  --is_success
    optional    string    body    Whether the session has been created. If this parameter is left blank, all sessions are queried.
    **true**: successfully created
    **false**: creation failed
  --machine_name
    optional    string    body    Application streaming server name.
  --public_ip
    optional    string    body    Egress IP address of the client.
  --query_begin_time
    optional    string    body    Start time of the search. The session start time serves as the search criterion. Only data within 30 days can be exported. The format is 2024-02-27T03:47:51.182Z: The **query_begin_time** and **query_end_time** parameters must either both be provided or both omitted. When omitted, data from the last month is exported.
  --query_end_time
    optional    string    body    End time of the search. The session start time serves as the search criterion. Only data within 30 days can be exported. The format is 2024-02-27T03:47. 51.182Z: The **query_begin_time** and **query_end_time** parameters must either both be provided or both omitted. When omitted, data from the last month is exported.
  --session_state
    optional    string    body    Application status. You can query statuses of multiple applications and separate statuses by commas (,).
    **Active**: The session is active. The user has logged in to and is using the session.
    **Disconnected**: The user has logged in, but the session is disconnected.
    **AppcInit**: The session is being initialized.
    **SignedOut**: The session has been logged out of.
    **InitFail**: The session fails to be initialized.
  --user_name
    optional    string    body    Username.
  --vm_ip
    optional    string    body    Server IP address.
```

## Examples

1. Run `hcloud WorkspaceApp ExportSessions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ExportSessions --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "app_server_group_id": "value",
    "is_success": "value",
    "machine_name": "value",
    "public_ip": "value",
    "query_begin_time": "value",
    "query_end_time": "value",
    "session_state": "value",
    "user_name": "value",
    "vm_ip": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp ExportSessions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    ID of the export task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
