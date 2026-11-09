# ExportUserConnection

Exports user login records.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/session/user-connection/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp ExportUserConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ExportUserConnection --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agent_version": "23.2.2.0423",
    "client_name": "Y002516E2p1",
    "client_type": "Windows 10",
    "client_version": "23.2.2.0",
    "connect_flag": "0",
    "connect_type": "2",
    "failed_code": "500",
    "failed_reason": "failedReason",
    "id": "8cdf5127036b11ee9f75fa163e289e5a",
    "login_end_time": "2022-03-07T10:40:43Z",
    "login_start_time": "2022-03-07T10:40:43Z",
    "machine_name": "APS-XS1QJ3TA7T",
    "machine_sid": "S-1-5-21-1213649063-4191095369-2401105760-1418",
    "public_ip": "0.0.0.0",
    "tenant_id": "a4da8115***464ead3a309130523f",
    "update_time": "2022-03-07T10:40:43Z",
    "user_name": "user001@wksapp***.huawei.com",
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
hcloud WorkspaceApp ExportUserConnection --cli-profile=profileName --cli-jsonInput=request.json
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
