# ListAppConnection

查询应用使用记录。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/session/app-connection`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    单次查询的大小[1-100]，默认值10。
  --offset
    optional    integer    query    查询的偏移量，默认值0。
  --agent_version
    optional    string    body    aps hda版本。
  --app_group_id
    optional    string    body    应用组id。
  --app_group_name
    optional    string    body    应用组名称。
  --app_name
    optional    string    body    应用名称，模糊查询。
  --brokering_end_time
    optional    string    body    登录应用结束时间，只支持导出30天内数据，格式 2022-10-31T08:07:39Z，参数中brokering_start_time与brokering_end_time必须同时存在或都不存在，都不存在时导出近一个月的数据。
  --brokering_start_time
    optional    string    body    登录应用开始时间，只支持导出30天内数据，格式 2022-10-31T08:07:39Z，参数中brokering_start_time与brokering_end_time必须同时存在或都不存在，都不存在时导出近一个月的数据。
  --client_name
    optional    string    body    客户端名称。
  --client_type
    optional    string    body    客户端操作系统类型：
    - Windows
    - Mac
  --client_version
    optional    string    body    客户端版本。
  --connection_failure_reason
    optional    string    body    连接失败原因。
  --failed_code
    optional    string    body    连接失败状态码。
  --id
    optional    string    body    主键。
  --machine_name
    optional    string    body    应用服务器名称。
  --public_ip
    optional    string    body    客户端出口ip。
  --sid
    optional    string    body    应用服务器sid。
  --tenant_id
    optional    string    body    租户id。
  --user_name
    optional    string    body    登录用户，模糊查询。
  --virtual_ip
    optional    string    body    会话虚拟ip。
  --vm_ip
    optional    string    body    应用服务器ip。
  --wi_ip
    optional    string    body    连接IP。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp ListAppConnection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ListAppConnection --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp ListAppConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N].id
    string    应用连接唯一标识ID。
  items.[N].sid
    string    应用服务器sid。
  items.[N].app_id
    string    应用id。
  items.[N].machine_name
    string    应用服务器名称。
  items.[N].user_name
    string    登录用户。
  items.[N].app_group_name
    string    应用组名称。
  items.[N].app_group_id
    string    应用组ID。
  items.[N].app_name
    string    应用名称。
  items.[N].brokering_time
    string    登录应用时间。
  items.[N].failed_code
    string    连接失败状态码。
  items.[N].connection_failure_reason
    string    连接失败原因。
  items.[N].client_mac
    string    客户端Mac。
  items.[N].client_name
    string    客户端名称。
  items.[N].client_ip
    string    客户端ip。
  items.[N].client_version
    string    客户端版本。
  items.[N].client_type
    string    客户端操作系统类型。
  items.[N].agent_version
    string    aps hda版本。
  items.[N].vm_ip
    string    应用服务器ip。
  items.[N].wi_ip
    string    连接IP。
  items.[N].tenant_id
    string    租户id。
  items.[N].virtual_ip
    string    会话虚拟ip。
  items.[N].public_ip
    string    客户端出口ip。
  items.[N].transaction_id
    string    事务id。
  items.[N].end_time
    string    登录应用结束时间。
  items.[N].aps_instance_id
    string    aps服务器ID。
  items.[N].aps_instance_name
    string    aps服务器名称。
  items.[N].aps_host_id
    string    wdh专属主机ID。
  items.[N].primary_server_group_id
    string    主服务器组ID。
  items.[N].secondary_server_group_id
    string    主服务器组ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "items": [
    {
      "agent_version": "23.5.0.0529",
      "app_group_id": "573743978327834675",
      "app_group_name": "云存储",
      "app_name": "云存储-Notepad++",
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
      "app_group_name": "云存储",
      "app_name": "云存储-Notepad++",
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
