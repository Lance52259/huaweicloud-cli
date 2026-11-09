# ListAppConnection

Queries application usage records.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/session/app-connection`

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

Run `hcloud WorkspaceApp ListAppConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListAppConnection --skeleton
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
hcloud WorkspaceApp ListAppConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
  items.[N].id
    string    Unique ID of an application connection.
  items.[N].sid
    string    Application server SID.
  items.[N].app_id
    string    Application ID.
  items.[N].machine_name
    string    Application server name.
  items.[N].user_name
    string    Login account.
  items.[N].app_group_name
    string    Application group name.
  items.[N].app_group_id
    string    Application group ID.
  items.[N].app_name
    string    Application name.
  items.[N].brokering_time
    string    Application login time.
  items.[N].failed_code
    string    Connection failure status code.
  items.[N].connection_failure_reason
    string    Connection failure cause.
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
    string    IP address of an application server.
  items.[N].wi_ip
    string    Connection IP address.
  items.[N].tenant_id
    string    Tenant ID.
  items.[N].virtual_ip
    string    Virtual IP address of a session.
  items.[N].public_ip
    string    Egress IP address of the client.
  items.[N].transaction_id
    string    Transaction ID.
  items.[N].end_time
    string    End time of application login.
  items.[N].aps_instance_id
    string    Application streaming server ID.
  items.[N].aps_instance_name
    string    Application streaming server name.
  items.[N].aps_host_id
    string    Workspace dedicated host ID.
  items.[N].primary_server_group_id
    string    Primary server group ID.
  items.[N].secondary_server_group_id
    string    Primary server group ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "items": [
    {
      "agent_version": "23.5.0.0529",
      "app_group_id": "573743978327834675",
      "app_group_name": "Cloud storage",
      "app_name": "Cloud storage-Notepad++",
      "brokering_time": "2023-06-06T14:13:48Z",
      "client_ip": "10.*73.109.160",
      "client_mac": "00-e0-***-58-08-33",
      "client_name": "DESKTOP-KDB5TN1",
      "client_type": "Windows 10",
      "client_version": "23.5.0.0",
      "connection_failure_reason": "",
      "failed_code": "",
      "id": "5af4a8c1047411ee9f75fa163e289e5a",
      "machine_name": "APS-XS1QJ3TA7T",
      "sid": "S-1-5-21-1213649063-4191095369-2401105760-1418",
      "tenant_id": "a4da8115c9d8464ead3a38309130523f",
      "user_name": "user001@wksapp***.huawei.com",
      "virtual_ip": "",
      "vm_ip": "10.*.248.130",
      "wi_ip": "192.**.10.*00\\#192.**.10.23"
    },
    {
      "agent_version": "23.5.0.0529",
      "app_group_id": "573743978327834675",
      "app_group_name": "Cloud storage",
      "app_name": "Cloud storage-Notepad++",
      "brokering_time": "2023-06-06T14:02:00Z",
      "client_ip": "10.*73.109.160",
      "client_mac": "00-e0-**-58-08-33",
      "client_name": "DESKTOP-KDB5TN1",
      "client_type": "Windows 10",
      "client_version": "23.5.0.0",
      "connection_failure_reason": "",
      "failed_code": "",
      "id": "b5442cb1047211ee9f75fa163e289e5a",
      "machine_name": "APS-XS1QJ3TA7T",
      "sid": "S-1-5-21-1213649063-4191095369-2401105760-1418",
      "tenant_id": "a4da8115c9d8464ead3a38309130523f",
      "user_name": "user001@wksapp***.huawei.com",
      "virtual_ip": "",
      "vm_ip": "10.*.248.130",
      "wi_ip": "192.**.10.*00\\#192.**.10.23"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
