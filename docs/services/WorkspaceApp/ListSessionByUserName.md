# ListSessionByUserName

根据用户名查询当前会话。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/session/user-session-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --user_name
    required    string    query    用户名。
```

## 请求示例

```bash
hcloud WorkspaceApp ListSessionByUserName --cli-profile=profileName --project_id=value --user_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  session_info_list.[N].id
    string    主键ID。
  session_info_list.[N].session_stamp
    string    会话标识。
  session_info_list.[N].os_session_id
    string    会话在hda的os中会话id。
  session_info_list.[N].protocol_type
    string    协议类型：
    - HDP
  session_info_list.[N].login_user
    string    当前会话的登录用户。
  session_info_list.[N].session_type
    string    会话类型，1表示共享桌面，2表示应用。
  session_info_list.[N].app_group_id
    string    App组ID。
  session_info_list.[N].app_server_group_id
    string    AppServer组ID。
  session_info_list.[N].pre_conn_time
    string    预连接时间。
  session_info_list.[N].start_time
    string    会话开始时间。
  session_info_list.[N].end_time
    string    会话结束时间。
  session_info_list.[N].status_continue_time
    string    状态持续时间。
  session_info_list.[N].machine_sid
    string    服务器SID。。
  session_info_list.[N].machine_name
    string    服务器名称。
  session_info_list.[N].session_state
    string    会话状态：
    - Active：运行中 
    - Disconnected：断开连接
    - AppcInit：初始化
    - SignedOut：已注销
    - InitFail：初始化失败
  session_info_list.[N].app_name
    string    会话中的应用名称。
  session_info_list.[N].client_mac
    string    客户端Mac地址。
  session_info_list.[N].client_name
    string    客户端名称。
  session_info_list.[N].client_ip
    string    客户端IP。
  session_info_list.[N].public_ip
    string    客户端出口ip。
  session_info_list.[N].client_version
    string    客户端版本。
  session_info_list.[N].client_type
    string    客户端类型。
  session_info_list.[N].agent_version
    string    agent版本。
  session_info_list.[N].vm_ip
    string    服务器IP。
  session_info_list.[N].failed_reason
    string    错误原因消息。
  session_info_list.[N].failed_code
    string    错误原因码。
  session_info_list.[N].last_update_status_time
    string    状态最后变化时间。
  session_info_list.[N].tenant_id
    string    租户ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
