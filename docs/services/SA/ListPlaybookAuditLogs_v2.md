# ListPlaybookAuditLogs

List audit logs.

- 云服务：SA（SA）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/instances/auditlogs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    ID of workspace
  --limit
    required    integer    query    limit
  --offset
    required    integer    query    offset
  --sort_dir
    optional    string    query    sort_dir. asc, desc
  --sort_key
    optional    string    query    sort_key
  --action_id
    optional    string    body    Action id.
  --action_name
    optional    string    body    action name.
  --end_time
    optional    string    body    end_time.
  --error_msg
    optional    string    body    error_msg.
  --input
    optional    string    body    input.
  --instance_id
    optional    string    body    Instance id.
  --instance_type
    optional    string    body    instance type.
  --log_level
    optional    string    body    log level.
  --output
    optional    string    body    output.
  --parent_instance_id
    optional    string    body    parent instance id.
  --start_time
    optional    string    body    start_time.
  --status
    optional    string    body    status.
  --trigger_type
    optional    string    body    trigger type.
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SA ListPlaybookAuditLogs/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SA ListPlaybookAuditLogs/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "action_name": "DisabledIp",
    "end_time": "2021-01-31T23:00:00Z",
    "error_msg": "error_msg",
    "input": "input",
    "instance_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "instance_type": "APP, AOP_WORKFLOW, SCRIPT, PLAYBOOK, TASK, DEBUG",
    "log_level": "DEBUG INFO WARN",
    "output": "output",
    "parent_instance_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "start_time": "2021-01-30T23:00:00Z",
    "status": "CREATED, RUNNING, FINISHED, RETRYING, TERMINATING, TERMINATED, FAILED",
    "trigger_type": "DEBUG, TIMER, EVENT, MANUAL"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SA ListPlaybookAuditLogs/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  audit_logs
    array    list of informations of Audit Log Info
  audit_logs.action_id
    string    Action id.
  audit_logs.action_name
    string    action name.
  audit_logs.end_time
    string    end_time.
  audit_logs.error_msg
    string    error_msg.
  audit_logs.input
    string    input.
  audit_logs.instance_id
    string    Instance id.
  audit_logs.instance_type
    string    instance type.
  audit_logs.log_level
    string    log level.
  audit_logs.output
    string    output.
  audit_logs.parent_instance_id
    string    parent instance id.
  audit_logs.start_time
    string    start_time.
  audit_logs.status
    string    status.
  audit_logs.trigger_type
    string    trigger type.
  count
    integer    tatal count
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "audit_logs": [
    {
      "action_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "action_name": "DisabledIp",
      "end_time": "2021-01-31T23:00:00Z",
      "error_msg": "error_msg",
      "input": "input",
      "instance_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "instance_type": "APP, AOP_WORKFLOW, SCRIPT, PLAYBOOK, TASK, DEBUG",
      "log_level": "DEBUG INFO WARN",
      "output": "output",
      "parent_instance_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "start_time": "2021-01-30T23:00:00Z",
      "status": "CREATED, RUNNING, FINISHED, RETRYING, TERMINATING, TERMINATED, FAILED",
      "trigger_type": "DEBUG, TIMER, EVENT, MANUAL"
    }
  ],
  "count": 41
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "CSB.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
