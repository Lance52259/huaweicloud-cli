# ShowPlaybookTopology

Show playbook Topology

- 云服务：SA（SA）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/instances/{{instance_id}}/topology`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    instance _id
  --workspace_id
    required    string    path    ID of workspace
```

## 请求示例

```bash
hcloud SA ShowPlaybookTopology/v2 --cli-profile=profileName --project_id=value --instance_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  action_instances
    array    Playbook action instances list
  action_instances.action
    string    -
  action_instances.action.action_id
    string    action id
  action_instances.action.action_type
    string    Type of action, aopworkflow, Script, Task and so on.
  action_instances.action.description
    string    The description, display only
  action_instances.action.id
    string    Id value
  action_instances.action.name
    string    The name, display only
  action_instances.action.playbook_id
    string    剧本ID
  action_instances.action.playbook_version_id
    string    剧本版本ID
  action_instances.action.project_id
    string    project_id
  action_instances.action.sort_order
    integer    sort_order
  action_instances.instance_log
    string    -
  action_instances.instance_log.action_id
    string    Action id.
  action_instances.instance_log.action_name
    string    action name.
  action_instances.instance_log.end_time
    string    end_time.
  action_instances.instance_log.error_msg
    string    error_msg.
  action_instances.instance_log.input
    string    input.
  action_instances.instance_log.instance_id
    string    Instance id.
  action_instances.instance_log.instance_type
    string    instance type.
  action_instances.instance_log.log_level
    string    log level.
  action_instances.instance_log.output
    string    output.
  action_instances.instance_log.parent_instance_id
    string    parent instance id.
  action_instances.instance_log.start_time
    string    start_time.
  action_instances.instance_log.status
    string    status.
  action_instances.instance_log.trigger_type
    string    trigger type.
  count
    integer    tatal count
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "action_instances": [
    {
      "action": {
        "action_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "action_type": "Workflow",
        "description": "This my XXXX",
        "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "name": "MyXXX",
        "playbook_id": "string",
        "playbook_version_id": "string",
        "project_id": "string",
        "sort_order": 0
      },
      "instance_log": {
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
