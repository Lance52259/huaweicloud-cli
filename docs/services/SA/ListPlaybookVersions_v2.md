# ListPlaybookVersions

List all versions of playbook.

- 云服务：SA（SA）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/{{playbook_id}}/versions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --playbook_id
    required    string    path    ID of playbook
  --workspace_id
    required    string    path    ID of workspace
  --approve_role
    optional    string    query    审核角色
  --enabled
    optional    integer    query    启用/禁用
  --limit
    optional    integer    query    request limit size
  --offset
    optional    integer    query    request offset, from 0
  --status
    optional    string    query    剧本版本状态，编辑中：EDITING  审核中：APPROVING  不通过：UNPASSED 已发布：PUBLISHED
  --version_type
    optional    integer    query    版本类型， 草稿版本：0  正式版本：1
```

## 请求示例

1. 执行 `hcloud SA ListPlaybookVersions/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SA ListPlaybookVersions/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "playbook_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "approve_role": "value",
    "enabled": 1,
    "limit": 1,
    "offset": 1,
    "status": "value",
    "version_type": 1
  }
}
```

```bash
hcloud SA ListPlaybookVersions/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    Error code
  data
    array    list of informations of playbook version
  data.action_strategy
    string    Strategy of action. sync or async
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
  page
    integer    current page size
  size
    integer    current page count
  total
    integer    tatal count
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "SOAR.0000",
  "data": [
    {
      "action_strategy": "sync",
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
      "run_mode": "automatic",
      "status": "editing",
      "trigger_type": "event",
      "update_time": "2021-01-30T23:00:00Z+0800",
      "version": "v1.1.1",
      "version_type": 0
    }
  ],
  "message": "Error message",
  "page": 10,
  "size": 3,
  "total": 41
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
