# CreatePlaybookVersion

Create playbook version.

- 云服务：SA（SA）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/{{playbook_id}}/versions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --playbook_id
    required    string    path    ID of playbook
  --workspace_id
    required    string    path    ID of workspace
  --action_strategy
    optional    string    body    Strategy of action. sync or async
  --actions.[N].action_id
    optional    string    body    action id
  --actions.[N].action_type
    optional    string    body    Type of action, aopworkflow, Script, Task and so on.
  --actions.[N].description
    optional    string    body    The description, display only
  --actions.[N].id
    optional    string    body    Id value
  --actions.[N].name
    optional    string    body    The name, display only
  --actions.[N].playbook_id
    optional    string    body    剧本ID
  --actions.[N].playbook_version_id
    optional    string    body    剧本版本ID
  --actions.[N].project_id
    optional    string    body    project_id
  --actions.[N].sort_order
    optional    integer    body    sort_order
  --dataclass_id
    optional    string    body    dataclass id.
  --dataobject_create
    optional    boolean    body    if trigger when dataobject is created
  --dataobject_delete
    optional    boolean    body    if trigger when dataobject is deleted
  --dataobject_update
    optional    boolean    body    if trigger when dataobject is updated
  --description
    optional    string    body    The description, display only
  --playbook_id
    optional    string    body    Playbook id.
  --rule_enable
    optional    boolean    body    过滤规则是否启用
  --rule_id
    optional    string    body    过滤规则ID
  --trigger_type
    optional    string    body    Strategy of action. event, timer
  --workspace_id
    optional    string    body    工作空间id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SA CreatePlaybookVersion/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SA CreatePlaybookVersion/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action_strategy": "sync",
    "actions": [
      {
        "action_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "action_type": "Workflow",
        "description": "This my XXXX",
        "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "name": "MyXXX",
        "playbook_id": "value",
        "playbook_version_id": "value",
        "project_id": "value",
        "sort_order": 1
      }
    ],
    "dataclass_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "dataobject_create": true,
    "dataobject_delete": true,
    "dataobject_update": true,
    "description": "This my XXXX",
    "playbook_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "rule_enable": true,
    "rule_id": "4185bbd2-9d18-4362-92cb-46df0b24fe4e",
    "trigger_type": "event",
    "workspace_id": "value"
  },
  "path": {
    "playbook_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SA CreatePlaybookVersion/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    Error code
  data
    string    -
  data.action_strategy
    string    Strategy of action. sync or async
  data.actions
    array    Information of actions.
  data.actions.action_id
    string    action id
  data.actions.action_type
    string    Type of action, aopworkflow, Script, Task and so on.
  data.actions.description
    string    The description, display only
  data.actions.id
    string    Id value
  data.actions.name
    string    The name, display only
  data.actions.playbook_id
    string    剧本ID
  data.actions.playbook_version_id
    string    剧本版本ID
  data.actions.project_id
    string    project_id
  data.actions.sort_order
    integer    sort_order
  data.approve_name
    string    审核者
  data.create_time
    string    Create time
  data.creator_id
    string    Creator id value
  data.dataclass_id
    string    bind dataclass id
  data.dataclass_name
    string    数据类名称
  data.dataobject_create
    boolean    if trigger when dataobject is created
  data.dataobject_delete
    boolean    if trigger when dataobject is deleted
  data.dataobject_id
    string    dataobject id
  data.dataobject_update
    boolean    if trigger when dataobject is updated
  data.description
    string    The description, display only
  data.enabled
    boolean    If is enabled, false for disenabled, true for enabled
  data.id
    string    Id value
  data.modifier_id
    string    Modifier id value
  data.playbook_id
    string    Playbook id.
  data.project_id
    string    Project id value
  data.rule_enable
    boolean    If the condition filter is enabled.
  data.rule_id
    string    过滤规则ID
  data.rules
    string    -
  data.rules.id
    string    Id value
  data.rules.project_id
    string    Project id value
  data.rules.rule
    string    Project id value
  data.run_mode
    string    Run mode of this playbook. automatic, manual
  data.status
    string    Status of approvement. editing, approving, unpassed, published
  data.trigger_type
    string    Strategy of action. event, timer
  data.update_time
    string    Update time
  data.version
    string    version
  data.version_type
    integer    版本类型
  message
    string    Error message
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "SOAR.0000",
  "data": {
    "action_strategy": "sync",
    "actions": [
      {
        "action_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "action_type": "Workflow",
        "description": "This my XXXX",
        "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "name": "MyXXX",
        "playbook_id": "string",
        "playbook_version_id": "string",
        "project_id": "string",
        "sort_order": 0
      }
    ],
    "approve_name": "string",
    "create_time": "2021-01-30T23:00:00Z+0800",
    "creator_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "dataclass_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "dataclass_name": "string",
    "dataobject_create": true,
    "dataobject_delete": true,
    "dataobject_id": "string",
    "dataobject_update": true,
    "description": "This my XXXX",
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
    "run_mode": "automatic",
    "status": "editing",
    "trigger_type": "event",
    "update_time": "2021-01-30T23:00:00Z+0800",
    "version": "v1.1.1",
    "version_type": 0
  },
  "message": "Error message"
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
