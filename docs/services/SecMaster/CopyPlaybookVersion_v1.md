# CopyPlaybookVersion

克隆剧本及版本（待下线）

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/versions/{{version_id}}/clone`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --version_id
    required    string    path    剧本版本ID
  --workspace_id
    required    string    path    工作空间ID
  --name
    optional    string    body    名称
```

## 请求示例

```bash
hcloud SecMaster CopyPlaybookVersion/v1 --cli-profile=profileName --project_id=value --version_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  message
    string    错误信息
  data.id
    string    剧本版本ID
  data.description
    string    描述
  data.create_time
    string    创建时间
  data.update_time
    string    更新时间
  data.project_id
    string    项目ID
  data.creator_id
    string    创建者ID
  data.modifier_id
    string    修改者ID
  data.playbook_id
    string    剧本ID
  data.version
    string    版本号
  data.enabled
    boolean    是否启用。（true--已启用，false-未启用）
  data.status
    string    剧本版本状态，编辑中：EDITING 审核中：APPROVING 不通过：UNPASSED 已发布：PUBLISHED
  data.action_strategy
    string    执行策略. 目前仅支持异步并发执行，对应值为ASYNC
  data.actions.[N].id
    string    剧本流程动作ID
  data.actions.[N].name
    string    流程动作名称
  data.actions.[N].description
    string    描述
  data.actions.[N].action_type
    string    **参数解释：**
    动作类型
    - AOP_WORKFLOW    流程
    
    **约束限制：**
    不涉及
    **取值范围：**
    - AOP_WORKFLOW
    
    **默认取值：**
    AOP_WORKFLOW
  data.actions.[N].action_id
    string    流程ID
  data.actions.[N].playbook_id
    string    剧本ID
  data.actions.[N].playbook_version_id
    string    剧本版本ID
  data.actions.[N].project_id
    string    项目ID
  data.rule_enable
    boolean    是否启用触发条件过滤器
  data.rules.id
    string    规则ID
  data.rules.project_id
    string    项目ID
  data.rules.rule
    string    触发规则
  data.dataclass_id
    string    数据类ID
  data.trigger_type
    string    剧本触发方式(EVENT--事件触发，TIMER--定时触发)
  data.dataobject_create
    boolean    标识数据对象是否创建时触发剧本
  data.dataobject_update
    boolean    标识数据对象是否更新时触发剧本
  data.dataobject_delete
    boolean    标识数据对象是否删除时触发剧本
  data.version_type
    integer    版本类型(0--草稿版本，1--正式版本)
  data.rule_id
    string    过滤规则ID
  data.dataclass_name
    string    数据类名称
  data.approve_name
    string    审核者
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": 0,
  "data": {
    "action_strategy": "sync",
    "actions": [
      {
        "action_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "action_type": "Workflow",
        "description": "This is a description.",
        "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "name": "name",
        "playbook_id": "string",
        "playbook_version_id": "string",
        "project_id": "string"
      }
    ],
    "approve_name": "string",
    "create_time": "2021-01-30T23:00:00Z+0800",
    "creator_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "dataclass_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "dataclass_name": "string",
    "dataobject_create": true,
    "dataobject_delete": true,
    "dataobject_update": true,
    "description": "This is a description.",
    "enabled": true,
    "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "modifier_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "playbook_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "rule_enable": true,
    "rule_id": "string",
    "rules": {
      "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "rule": "909494e3-558e-46b6-a9eb-07a8e18ca62f"
    },
    "status": "editing",
    "trigger_type": "event",
    "update_time": "2021-01-30T23:00:00Z+0800",
    "version": "v1.1.1",
    "version_type": 1
  },
  "message": "success"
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
