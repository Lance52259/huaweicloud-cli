# ExportUserConnection

导出用户登录记录。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/session/user-connection/export`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --agent_version
    optional    string    body    aps hda版本。
  --client_name
    optional    string    body    客户端名称。
  --client_type
    optional    string    body    客户端操作系统类型：
    - Mac
    - Windows
  --client_version
    optional    string    body    客户端版本。
  --connect_flag
    optional    string    body    连接标志，目前值为0。
  --connect_type
    optional    string    body    用户连接类别,1代表共享桌面，2代表普通应用。
  --failed_code
    optional    string    body    连接失败状态码。
  --failed_reason
    optional    string    body    连接失败原因。
  --id
    optional    string    body    登录记录唯一标识ID。
  --login_end_time
    optional    string    body    登录应用结束时间，只支持导出30天内数据，格式 2022-10-31T08:07:39Z，参数中login_start_time与login_end_time必须同时存在或都不存在，都不存在时导出近一个月的数据。
  --login_start_time
    optional    string    body    登录应用开始时间，只支持导出30天内数据，格式 2022-10-31T08:07:39Z，参数中login_start_time与login_end_time必须同时存在或都不存在，都不存在时导出近一个月的数据。
  --machine_name
    optional    string    body    应用服务器名称。
  --machine_sid
    optional    string    body    应用服务器sid。
  --public_ip
    optional    string    body    客户端出口ip。
  --tenant_id
    optional    string    body    租户id。
  --update_time
    optional    string    body    登录应用开始时间，只支持导出30天内数据，格式 2022-10-31T08:07:39Z。
  --user_name
    optional    string    body    登录用户名称。
  --virtual_ip
    optional    string    body    会话虚拟ip。
  --vm_ip
    optional    string    body    应用服务器ip。
  --wi_ip
    optional    string    body    连接IP。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp ExportUserConnection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ExportUserConnection --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp ExportUserConnection --cli-profile=profileName --cli-jsonInput=request.json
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
