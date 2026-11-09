# ExportSessions

Exports the user session list.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/session/list-sessions/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp ExportSessions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ExportSessions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_server_group_id": "xxxxxxxxxyyyyyyyyaaaaaaabbbbbbbb",
    "is_success": "true",
    "machine_name": "name",
    "public_ip": "10.0.0.1",
    "query_begin_time": "2024-02-27T03:47:51.182Z",
    "query_end_time": "2024-02-27T03:47:51.182Z",
    "session_state": "Active",
    "user_name": "user005",
    "vm_ip": "10.0.0.1"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp ExportSessions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    ID of the export task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
