# ListSessions

查询用户会话列表。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/session/list-sessions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --query_begin_time
    required    string    query    搜索开始时间，以会话开始时间为条件查询，格式2024-02-27T03:47:51.182Z。
  --query_end_time
    required    string    query    搜索结束时间，以会话开始时间为条件查询，格式2024-02-27T03:47:51.182Z。
  --app_server_group_id
    optional    string    query    AppServer组ID。
  --is_success
    optional    string    query    会话是否创建成功,默认不填则查询全部
    * 'true' - 会话创建成功
    * 'false' - 会话创建失败
  --limit
    optional    integer    query    单次查询的大小[1-100]，默认值10。
  --machine_name
    optional    string    query    应用服务器名称。
  --offset
    optional    integer    query    查询的偏移量，默认值0。
  --public_ip
    optional    string    query    客户端出口IP。
  --session_state
    optional    string    query    应用状态，支持查询多个，中间用英文逗号分隔：
    * `Active` - 会话当前处于活动状态，有用户登录并且正在使用。
    * `Disconnected` - 用户已经登录但会话处于断开连接状态。
    * `AppcInit` - 会话正在初始化。
    * `SignedOut` - 会话已注销。
    * `InitFail` - 会话初始化失败。
  --user_name
    optional    string    query    用户名。
  --vm_ip
    optional    string    query    服务器IP。
```

## 请求示例

1. 执行 `hcloud WorkspaceApp ListSessions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ListSessions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud WorkspaceApp ListSessions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N].id
    string    主键ID。
  items.[N].session_stamp
    string    会话标识。
  items.[N].os_session_id
    string    会话在hda的os中会话id。
  items.[N].protocol_type
    string    协议类型。
  items.[N].login_user
    string    当前会话的登录用户。
  items.[N].session_type
    string    会话类型，1表示共享桌面，2表示应用。
  items.[N].app_server_group_id
    string    AppServer组ID。
  items.[N].app_server_group_name
    string    AppServer组名称。
  items.[N].pre_conn_time
    string    预连接时间。
  items.[N].start_time
    string    会话开始时间。
  items.[N].end_time
    string    会话结束时间。
  items.[N].status_continue_time
    string    状态持续时间。
  items.[N].machine_sid
    string    服务器SID。
  items.[N].machine_name
    string    服务器名称。
  items.[N].session_state
    string    会话状态。
  items.[N].app_name
    string    会话中的应用名称。
  items.[N].client_mac
    string    客户端Mac地址。
  items.[N].client_name
    string    客户端名称。
  items.[N].client_ip
    string    客户端IP。
  items.[N].public_ip
    string    客户端出口ip。
  items.[N].client_version
    string    客户端版本。
  items.[N].client_type
    string    客户端类型。
  items.[N].agent_version
    string    agent版本。
  items.[N].vm_ip
    string    服务器IP。
  items.[N].failed_reason
    string    错误原因消息。
  items.[N].failed_code
    string    错误原因码。
  items.[N].last_update_status_time
    string    状态最后变化时间。
  items.[N].tenant_id
    string    租户ID。
  items.[N].primary_server_group_id
    string    主服务器组ID。
  items.[N].secondary_server_group_id
    string    备服务器组ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 20,
  "items": [
    {
      "agent_version": "23.5.0.0606",
      "app_server_group_id": "e75fef51-bbb7-489c-b4bd-63e0587faa41",
      "app_server_group_name": "TEST-勿动",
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
