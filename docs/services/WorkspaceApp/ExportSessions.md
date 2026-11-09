# ExportSessions

导出用户会话列表。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/session/list-sessions/export`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_server_group_id
    optional    string    body    AppServer组ID。
  --is_success
    optional    string    body    会话是否创建成功,默认不填则查询全部
    * 'true' - 会话创建成功
    * 'false' - 会话创建失败
  --machine_name
    optional    string    body    应用服务器名称。
  --public_ip
    optional    string    body    客户端出口IP。
  --query_begin_time
    optional    string    body    搜索开始时间，以会话开始时间为条件查询，只支持导出30天内数据，格式2024-02-27T03:47:51.182Z，参数中query_begin_time与query_end_time必须同时存在或都不存在，都不存在时导出近一个月的数据。
  --query_end_time
    optional    string    body    搜索结束时间，以会话开始时间为条件查询，只支持导出30天内数据，格式2024-02-27T03:47:51.182Z，参数中query_begin_time与query_end_time必须同时存在或都不存在，都不存在时导出近一个月的数据。
  --session_state
    optional    string    body    应用状态，支持查询多个，中间用英文逗号分隔：
    * `Active` - 会话当前处于活动状态，有用户登录并且正在使用。
    * `Disconnected` - 用户已经登录但会话处于断开连接状态。
    * `AppcInit` - 会话正在初始化。
    * `SignedOut` - 会话已注销。
    * `InitFail` - 会话初始化失败。
  --user_name
    optional    string    body    用户名。
  --vm_ip
    optional    string    body    服务器IP。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp ExportSessions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ExportSessions --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_server_group_id": "xxxxxxxxxyyyyyyyyaaaaaaabbbbbbbb",
    "is_success": "true",
    "machine_name": "name",
    "public_ip": "10.0.0.1",
    "query_begin_time": "2024-02-27T03:47:51.182Z",
    "query_end_time": "2024-02-27T03:47:51.182Z",
    "session_state": "Active",
    "user_name": "user005",
    "vm_ip": "10.0.0.1"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp ExportSessions --cli-profile=profileName --cli-jsonInput=request.json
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
