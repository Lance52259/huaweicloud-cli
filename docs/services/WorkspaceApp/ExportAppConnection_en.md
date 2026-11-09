# ExportAppConnection

Exports application usage records.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/session/app-connection/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --agent_version
    optional    string    body    APS HDA version.
  --app_group_id
    optional    string    body    Application group ID.
  --app_group_name
    optional    string    body    Application group name.
  --app_name
    optional    string    body    Application name. Fuzzy match is supported.
  --brokering_end_time
    optional    string    body    End time of application login. The format is 2022-10-31 08:07:39.
  --brokering_start_time
    optional    string    body    Start time of application login. The format is 2022-10-31 08:07:39.
  --client_name
    optional    string    body    Client name.
  --client_type
    optional    string    body    Client OS type.
    - **Windows**
    - **Mac**
  --client_version
    optional    string    body    Client version.
  --connection_failure_reason
    optional    string    body    Connection failure cause.
  --failed_code
    optional    string    body    Connection failure status code.
  --id
    optional    string    body    Primary key.
  --machine_name
    optional    string    body    Application server name.
  --public_ip
    optional    string    body    Egress IP address of the client.
  --sid
    optional    string    body    Application server SID.
  --tenant_id
    optional    string    body    Tenant ID.
  --user_name
    optional    string    body    Current login user. Fuzzy query is supported.
  --virtual_ip
    optional    string    body    Virtual IP address of a session.
  --vm_ip
    optional    string    body    Application server IP address.
  --wi_ip
    optional    string    body    Connection IP address.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp ExportAppConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ExportAppConnection --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agent_version": "1.1",
    "app_group_id": "1",
    "app_group_name": "appGroupName",
    "app_name": "appName",
    "brokering_end_time": "2022-03-07T10:40:43Z",
    "brokering_start_time": "2022-03-07T10:40:43Z",
    "client_name": "clientName",
    "client_type": "clientType",
    "client_version": "clientVersion",
    "connection_failure_reason": "connectionFailureReason",
    "failed_code": "500",
    "id": "1",
    "machine_name": "machineName",
    "public_ip": "0.0.0.0",
    "sid": "sid",
    "tenant_id": "1",
    "user_name": "userName",
    "virtual_ip": "0.0.0.0",
    "vm_ip": "0.0.0.0",
    "wi_ip": "0.0.0.0"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp ExportAppConnection --cli-profile=profileName --cli-jsonInput=request.json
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
