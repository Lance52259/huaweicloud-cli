# ExportAppConnection

导出应用使用记录。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/session/app-connection/export`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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

执行 `hcloud WorkspaceApp ExportAppConnection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ExportAppConnection --skeleton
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
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp ExportAppConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    导出任务id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
