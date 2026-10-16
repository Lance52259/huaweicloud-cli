# ShowPlaybookTopology

查询剧本拓扑关系

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/instances/{{instance_id}}/topology`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    剧本实例ID
  --workspace_id
    required    string    path    工作空间ID
```

## 请求示例

```bash
hcloud SecMaster ShowPlaybookTopology/v1 --cli-profile=profileName --project_id=value --instance_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数
  action_instances.[N].action.id
    string    剧本流程动作ID
  action_instances.[N].action.name
    string    流程动作名称
  action_instances.[N].action.description
    string    描述
  action_instances.[N].action.action_type
    string    **参数解释：**
    动作类型
    - AOP_WORKFLOW    流程
    
    **约束限制：**
    不涉及
    **取值范围：**
    - AOP_WORKFLOW
    
    **默认取值：**
    AOP_WORKFLOW
  action_instances.[N].action.action_id
    string    流程ID
  action_instances.[N].action.playbook_id
    string    剧本ID
  action_instances.[N].action.playbook_version_id
    string    剧本版本ID
  action_instances.[N].action.project_id
    string    项目ID
  action_instances.[N].instance_log.instance_type
    string    实例类型（AOP_WORKFLOW--流程, SCRIPT--脚本, PLAYBOOK--剧本）
  action_instances.[N].instance_log.action_id
    string    流程ID
  action_instances.[N].instance_log.action_name
    string    流程名称
  action_instances.[N].instance_log.instance_id
    string    实例ID
  action_instances.[N].instance_log.parent_instance_id
    string    父节点实例ID
  action_instances.[N].instance_log.log_level
    string    日志级别
  action_instances.[N].instance_log.input
    string    输入
  action_instances.[N].instance_log.output
    string    输出
  action_instances.[N].instance_log.error_msg
    string    错误信息
  action_instances.[N].instance_log.start_time
    string    开始时间
  action_instances.[N].instance_log.end_time
    string    结束时间
  action_instances.[N].instance_log.status
    string    状态。(RUNNING--运行中、FINISHED--成功、FAILED--失败、RETRYING--重试中、TERMINATING--终止中、TERMINATED--已终止)
  action_instances.[N].instance_log.trigger_type
    string    触发类型. TIMER--定时触发, EVENT--事件触发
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
        "description": "This is a description.",
        "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "name": "name",
        "playbook_id": "string",
        "playbook_version_id": "string",
        "project_id": "string"
      },
      "instance_log": {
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
