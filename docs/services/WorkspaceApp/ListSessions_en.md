# ListSessions

Queries user sessions.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/session/list-sessions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --query_begin_time
    required    string    query    Search start time. The search is performed based on the session start time. A time example is 2024-02-27T03:47:51.182Z.
  --query_end_time
    required    string    query    Search end time. The search is performed based on the session end time. A time example is 2024-02-27T03:47:51.182Z.
  --app_server_group_id
    optional    string    query    Application streaming server group ID.
  --is_success
    optional    string    query    Whether the session has been created. If this parameter is left blank, all sessions are queried.
    **true**: successfully created
    **false**: creation failed
  --limit
    optional    integer    query    The number of records for each query ranges from 1 to 100. The default value is **10**.
  --machine_name
    optional    string    query    Application streaming server name.
  --offset
    optional    integer    query    Query offset. The default value is **0**.
  --public_ip
    optional    string    query    Egress IP address of the client.
  --session_state
    optional    string    query    Application status. You can query statuses of multiple applications and separate statuses by commas (,).
    **Active**: The session is active. The user has logged in to and is using the session.
    **Disconnected**: The user has logged in, but the session is disconnected.
    **AppcInit**: The session is being initialized.
    **SignedOut**: The session has been logged out of.
    **InitFail**: The session fails to be initialized.
  --user_name
    optional    string    query    Username.
  --vm_ip
    optional    string    query    Server IP address.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp ListSessions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListSessions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_server_group_id": "value",
    "is_success": "value",
    "limit": 1,
    "machine_name": "value",
    "offset": 1,
    "public_ip": "value",
    "query_begin_time": "value",
    "query_end_time": "value",
    "session_state": "value",
    "user_name": "value",
    "vm_ip": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp ListSessions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
  items.[N].id
    string    Primary key ID.
  items.[N].session_stamp
    string    Session ID.
  items.[N].os_session_id
    string    Session ID in the HDA OS.
  items.[N].protocol_type
    string    Protocol type.
  items.[N].login_user
    string    Login user of the current session.
  items.[N].session_type
    string    Session type. The value **1** indicates shared desktop, and the value **2** indicates application.
  items.[N].app_server_group_id
    string    Application streaming server group ID.
  items.[N].app_server_group_name
    string    Application streaming server group name.
  items.[N].pre_conn_time
    string    Pre-connection time.
  items.[N].start_time
    string    Start time of a session.
  items.[N].end_time
    string    End time of a session.
  items.[N].status_continue_time
    string    Status duration.
  items.[N].machine_sid
    string    Server SID.
  items.[N].machine_name
    string    Server name.
  items.[N].session_state
    string    Session status.
  items.[N].app_name
    string    Application name in a session.
  items.[N].client_mac
    string    Client MAC address.
  items.[N].client_name
    string    Client name.
  items.[N].client_ip
    string    Client IP address.
  items.[N].public_ip
    string    Egress IP address of the client.
  items.[N].client_version
    string    Client version.
  items.[N].client_type
    string    Client type.
  items.[N].agent_version
    string    Agent version.
  items.[N].vm_ip
    string    Server IP address.
  items.[N].failed_reason
    string    Error cause message.
  items.[N].failed_code
    string    Error cause code.
  items.[N].last_update_status_time
    string    Last status change time.
  items.[N].tenant_id
    string    Tenant ID.
  items.[N].primary_server_group_id
    string    Primary server group ID.
  items.[N].secondary_server_group_id
    string    Standby server group ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 20,
  "items": [
    {
      "agent_version": "23.5.0.0606",
      "app_server_group_id": "e75fef51-bbb7-489c-b4bd-63e0587faa41",
      "app_server_group_name": "TEST - Do not modify",
      "failed_code": "",
      "failed_reason": "",
      "id": "0a0666f634a54131826bf688058d0bc6",
      "login_user": "XXX@wksapp.huawei.com",
      "machine_name": "APS-CUY5MR45XX",
      "machine_sid": "S-1-5-21-1908276142-124560728-768171367-3204",
      "pre_conn_time": "2024-03-13T03:12:47Z",
      "protocol_type": "HDP",
      "session_stamp": "S-1-5-21-1908276142-124560728-768171367-3204-XXXXX@wksapp.huawei.com-HDP-2",
      "session_state": "AppcInit",
      "session_type": "2",
      "start_time": "2024-03-13T03:12:47Z",
      "tenant_id": "26a0420e9e284569a23f1b2f7d9b5011",
      "vm_ip": "172.*.*.218"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
