# ExportUserConnection

Exports user login records.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/session/user-connection/export`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --agent_version
    optional    string    body    APS HDA version.
  --client_name
    optional    string    body    Client name.
  --client_type
    optional    string    body    Client OS type.
    - **Mac**
    - **Windows**
  --client_version
    optional    string    body    Client version.
  --connect_flag
    optional    string    body    Connection flag. The current value is **0**.
  --connect_type
    optional    string    body    Connection type.
  --failed_code
    optional    string    body    Connection failure status code.
  --failed_reason
    optional    string    body    Connection failure cause.
  --id
    optional    string    body    Unique ID of a login record.
  --login_end_time
    optional    string    body    End time of application login. The format is 2022-10-31 08:07:39.
  --login_start_time
    optional    string    body    Start time of application login. The format is 2022-10-31 08:07:39.
  --machine_name
    optional    string    body    Application server name.
  --machine_sid
    optional    string    body    Application server SID.
  --public_ip
    optional    string    body    Egress IP address of the client.
  --tenant_id
    optional    string    body    Tenant ID.
  --update_time
    optional    string    body    Start time of application login. The format is 2022-10-31 08:07:39.
  --user_name
    optional    string    body    Login username.
  --virtual_ip
    optional    string    body    Virtual IP address of a session.
  --vm_ip
    optional    string    body    Application server IP address.
  --wi_ip
    optional    string    body    Connection IP address.
```

## Examples

1. Run `hcloud WorkspaceApp ExportUserConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ExportUserConnection --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "agent_version": "value",
    "client_name": "value",
    "client_type": "value",
    "client_version": "value",
    "connect_flag": "value",
    "connect_type": "value",
    "failed_code": "value",
    "failed_reason": "value",
    "id": "value",
    "login_end_time": "value",
    "login_start_time": "value",
    "machine_name": "value",
    "machine_sid": "value",
    "public_ip": "value",
    "tenant_id": "value",
    "update_time": "value",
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
hcloud WorkspaceApp ExportUserConnection --cli-profile=profileName --cli-jsonInput=request.json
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
