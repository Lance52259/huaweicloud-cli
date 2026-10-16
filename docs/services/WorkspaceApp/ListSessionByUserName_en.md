# ListSessionByUserName

Queries current session by username.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/session/user-session-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --user_name
    required    string    query    Username.
```

## Examples

```bash
hcloud WorkspaceApp ListSessionByUserName --cli-profile=profileName --project_id=value --user_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  session_info_list.[N].id
    string    Primary key ID.
  session_info_list.[N].session_stamp
    string    Session ID.
  session_info_list.[N].os_session_id
    string    ID of a session in the OS of the HDA.
  session_info_list.[N].protocol_type
    string    Protocol type.
    - **HDP**
  session_info_list.[N].login_user
    string    Login user of the current session.
  session_info_list.[N].session_type
    string    Session type. The value **1** indicates desktop sharing, and the value **2** indicates application.
  session_info_list.[N].app_group_id
    string    Application group ID.
  session_info_list.[N].app_server_group_id
    string    AppServer group ID.
  session_info_list.[N].pre_conn_time
    string    Pre-connection time.
  session_info_list.[N].start_time
    string    Start time of a session.
  session_info_list.[N].end_time
    string    Session end time.
  session_info_list.[N].status_continue_time
    string    Status duration.
  session_info_list.[N].machine_sid
    string    Server SID.
  session_info_list.[N].machine_name
    string    Server name.
  session_info_list.[N].session_state
    string    Session status.
    - **Active**: The session is active.
    - **Disconnected**: The session is disconnected.
    - **AppcInit**: The session is being initialized.
    - **SignedOut**: The session is logged out.
    - **InitFail**: The session fails to be initialized.
  session_info_list.[N].app_name
    string    Application name in a session.
  session_info_list.[N].client_mac
    string    Client MAC address.
  session_info_list.[N].client_name
    string    Client name.
  session_info_list.[N].client_ip
    string    Client IP address.
  session_info_list.[N].public_ip
    string    Egress IP address of the client.
  session_info_list.[N].client_version
    string    Client version.
  session_info_list.[N].client_type
    string    Client type.
  session_info_list.[N].agent_version
    string    Agent version.
  session_info_list.[N].vm_ip
    string    Server IP address.
  session_info_list.[N].failed_reason
    string    Error cause message.
  session_info_list.[N].failed_code
    string    Error cause code.
  session_info_list.[N].last_update_status_time
    string    Last status change time.
  session_info_list.[N].tenant_id
    string    Tenant ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "session_info_list": [
    {
      "agent_version": "21.12.0.11461",
      "client_ip": "10.**.**.239",
      "client_mac": "3c-7c-3f-**-e4-04",
      "client_name": "proven",
      "client_type": "Windows 10 Enterprise",
      "client_version": "22.4.2.12888",
      "end_time": "0001-01-01 00:00:00",
      "failed_code": "WKS.00000000",
      "failed_reason": "success",
      "id": "a7db732e1ad511edaf56fa163ed8e03f",
      "login_user": "zeng**long@wksapp.****huawei.com",
      "machine_sid": "S-1-5-21-1908276142-**4560728-768171367-1358",
      "pre_conn_time": "2022-08-13 07:00:20",
      "protocol_type": "Hdp",
      "session_stamp": "S-1-5-21-1908276142-124560728-768171367-1358-zeng**long@wksapp.****huawei.com-HDP-_1",
      "session_state": "AppcInit",
      "session_type": "1",
      "start_time": "2022-08-13 07:00:20",
      "tenant_id": "26a0420e9e284569a23f1b2f7d9b5011",
      "vm_ip": "172.**.**.26"
    },
    {
      "agent_version": "23.2.0.0314",
      "app_group_id": "587004825166675968",
      "app_name": "HDTransmission,winlogon,HDTerminalExplorer,slui,HDTerminalAssist,fontdrvhost,TSTheme,ChsIME,ctfmon,csrss,HDTerminalSystem,dwm,ChsIME,sihost,HDTerminalDisplay,TabTip32,svchost,svchost,HDTerminalUser,taskhostw,TabTip",
      "app_server_group_id": "fb8a92be-ebc1-4dac-9a4c-1590518d140a",
      "client_ip": "10.*.97.212",
      "client_mac": "3c-7c-3f-**-e4-04",
      "client_name": "proven",
      "client_type": "Windows 10 Enterprise",
      "client_version": "23.2.2.0",
      "end_time": "0001-01-01 00:00:00",
      "failed_code": "WKS.00000000",
      "failed_reason": "success",
      "id": "9d123d5e0f36419c9b345efcd031a92e",
      "login_user": "zeng**long@wksapp.****huawei.com",
      "machine_name": "APS-6NGU98Y4W4",
      "machine_sid": "S-1-5-21-1908276142-***560728-768171367-3006",
      "os_session_id": "2",
      "pre_conn_time": "2023-07-07 03:04:06",
      "protocol_type": "Hdp",
      "session_stamp": "S-1-5-21-1908276142-124560728-768171367-3006-zeng**long@wksapp.****huawei.com-HDP-2",
      "session_state": "AppcInit",
      "session_type": "2",
      "start_time": "2023-07-07 03:04:06",
      "tenant_id": "26a0420e9e284569a23f1b2f7d9b5011",
      "vm_ip": "172.*.*.41"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
