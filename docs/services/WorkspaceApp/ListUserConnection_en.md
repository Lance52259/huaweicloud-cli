# ListUserConnection

Queries user login records.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/session/user-connection`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    The number of records for each query ranges from 1 to 100. The default value is **10**.
  --offset
    optional    integer    query    Query offset. The default value is **0**.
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

Run `hcloud WorkspaceApp ListUserConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListUserConnection --skeleton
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
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp ListUserConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
  items.[N].id
    string    Primary key.
  items.[N].connect_type
    string    Connection type.
  items.[N].user_name
    string    Login user.
  items.[N].desktop_group_name
    string    Desktop group name.
  items.[N].pre_conn_time
    string    Pre-connection time.
  items.[N].start_time
    string    Start time.
  items.[N].end_time
    string    End time.
  items.[N].machine_sid
    string    Application server SID.
  items.[N].machine_name
    string    Application server name.
  items.[N].failed_reason
    string    Connection failure cause.
  items.[N].failed_code
    string    Connection failure status code.
  items.[N].client_mac
    string    Client MAC address.
  items.[N].client_name
    string    Client name.
  items.[N].client_ip
    string    Client IP address.
  items.[N].client_version
    string    Client version.
  items.[N].client_type
    string    Client OS type.
  items.[N].agent_version
    string    APS HDA version.
  items.[N].vm_ip
    string    Application server IP address.
  items.[N].connect_flag
    string    Connection flag.
  items.[N].wi_ip
    string    Connection IP address.
  items.[N].update_time
    string    Update time.
  items.[N].tenant_id
    string    Tenant ID.
  items.[N].virtual_ip
    string    Virtual IP address of a session.
  items.[N].public_ip
    string    Egress IP address of the client.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "items": [
    {
      "agent_version": "23.2.2.0423",
      "client_ip": "10.*73.108.206",
      "client_mac": "c8-d9-d2-**-3a-57",
      "client_name": "Y002516E2p1",
      "client_type": "Windows 10",
      "client_version": "23.2.2.0",
      "connect_flag": "0",
      "connect_type": "2",
      "failed_code": "",
      "failed_reason": "",
      "id": "394",
      "machine_name": "APS-XS1QJ3TA7T",
      "machine_sid": "S-1-5-21-1213649063-4191095369-2401105760-1418",
      "pre_conn_time": "2023-06-05T03:34:43Z",
      "start_time": "2023-06-05T06:37:47Z",
      "tenant_id": "a4da8115c9d8464ead3a38309130523f",
      "update_time": "2023-06-05T06:37:47Z",
      "user_name": "user001@wksapp***.huawei.com",
      "virtual_ip": "",
      "vm_ip": "10.*.248.130",
      "wi_ip": "192.**.10.*00\\#192.**.10.23"
    },
    {
      "agent_version": "23.5.0.0519",
      "client_ip": "10.**.**.151",
      "client_mac": "68-05-ca-**-c7-98",
      "client_name": "kdjhfkjhdghschd",
      "client_type": "Windows 10",
      "client_version": "23.5.0.0",
      "connect_flag": "0",
      "connect_type": "2",
      "end_time": "2023-05-23T09:16:15Z",
      "failed_code": "",
      "failed_reason": "",
      "id": "112",
      "machine_name": "APS-Z5OV9E157G",
      "machine_sid": "S-1-5-21-1213649063-4191095369-2401105760-1395",
      "pre_conn_time": "2023-05-23T09:10:03Z",
      "start_time": "2023-05-23T09:10:04Z",
      "tenant_id": "a4da8115c9d8464ead3a38309130523f",
      "update_time": "2023-05-23T09:16:15Z",
      "user_name": "nas01@wksapp***.huawei.com",
      "virtual_ip": "",
      "vm_ip": "10.*.83.5",
      "wi_ip": "192.**.10.*00\\#192.**.10.23"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
