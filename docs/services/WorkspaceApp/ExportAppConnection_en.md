# ExportAppConnection

Exports application usage records.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/session/app-connection/export`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud WorkspaceApp ExportAppConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ExportAppConnection --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "agent_version": "value",
    "app_group_id": "value",
    "app_group_name": "value",
    "app_name": "value",
    "brokering_end_time": "value",
    "brokering_start_time": "value",
    "client_name": "value",
    "client_type": "value",
    "client_version": "value",
    "connection_failure_reason": "value",
    "failed_code": "value",
    "id": "value",
    "machine_name": "value",
    "public_ip": "value",
    "sid": "value",
    "tenant_id": "value",
    "user_name": "value",
    "virtual_ip": "value",
    "vm_ip": "value",
    "wi_ip": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp ExportAppConnection --cli-profile=profileName --cli-jsonInput=request.json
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
