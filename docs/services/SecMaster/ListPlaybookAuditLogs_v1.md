# ListPlaybookAuditLogs

查询剧本实例审计日志

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/instances/auditlogs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --limit
    required    integer    query    分页查询参数，用于指定一次查询最多的结果数，从1开始，limit 和 offset相加需要小于10000
  --offset
    required    integer    query    分页查询参数，用于指定查询结果的起始位置，从0开始，limit 和 offset相加需要小于10000
  --sort_dir
    optional    string    query    排序顺序
  --sort_key
    optional    string    query    **参数解释：**
    排序字段
    - start_time    开始时间
    - end_time 结束时间
    
    **约束限制：**
    不涉及
    **取值范围：**
    - start_time
    - end_time
    
    **默认取值：**
    无
  --action_id
    optional    string    body    流程ID
  --action_name
    optional    string    body    流程名称
  --end_time
    optional    string    body    结束时间
  --error_msg
    optional    string    body    错误信息
  --input
    optional    string    body    输入
  --instance_id
    optional    string    body    实例ID
  --instance_type
    optional    string    body    实例类型（AOP_WORKFLOW--流程, SCRIPT--脚本, PLAYBOOK--剧本）
  --log_level
    optional    string    body    日志级别
  --output
    optional    string    body    输出
  --parent_instance_id
    optional    string    body    父节点实例ID
  --start_time
    optional    string    body    开始时间
  --status
    optional    string    body    状态。(RUNNING--运行中、FINISHED--成功、FAILED--失败、RETRYING--重试中、TERMINATING--终止中、TERMINATED--已终止)
  --trigger_type
    optional    string    body    触发类型. TIMER--定时触发, EVENT--事件触发
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster ListPlaybookAuditLogs/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListPlaybookAuditLogs/v1 --skeleton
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
    "instance_type": "AOP_WORKFLOW, SCRIPT, PLAYBOOK, TASK, DEBUG",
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
hcloud SecMaster ListPlaybookAuditLogs/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总条数
  audit_logs.[N].instance_type
    string    实例类型（AOP_WORKFLOW--流程, SCRIPT--脚本, PLAYBOOK--剧本）
  audit_logs.[N].action_id
    string    流程ID
  audit_logs.[N].action_name
    string    流程名称
  audit_logs.[N].instance_id
    string    实例ID
  audit_logs.[N].parent_instance_id
    string    父节点实例ID
  audit_logs.[N].log_level
    string    日志级别
  audit_logs.[N].input
    string    输入
  audit_logs.[N].output
    string    输出
  audit_logs.[N].error_msg
    string    错误信息
  audit_logs.[N].start_time
    string    开始时间
  audit_logs.[N].end_time
    string    结束时间
  audit_logs.[N].status
    string    状态。(RUNNING--运行中、FINISHED--成功、FAILED--失败、RETRYING--重试中、TERMINATING--终止中、TERMINATED--已终止)
  audit_logs.[N].trigger_type
    string    触发类型. TIMER--定时触发, EVENT--事件触发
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
      "input": "这是一个输入",
      "instance_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "instance_type": "APP, AOP_WORKFLOW, SCRIPT, PLAYBOOK, TASK, DEBUG",
      "log_level": "DEBUG INFO WARN",
      "output": "这是一个输出",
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
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
