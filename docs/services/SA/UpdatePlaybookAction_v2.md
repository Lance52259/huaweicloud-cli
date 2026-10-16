# UpdatePlaybookAction

Update action.

- 云服务：SA（SA）
- 接口版本：v2
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/versions/{{version_id}}/actions/{{action_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action_id
    required    string    path    ID of action
  --version_id
    required    string    path    version Id value
  --workspace_id
    required    string    path    ID of workspace
  --action_id
    optional    string    body    action id.
  --action_type
    optional    string    body    Type of this action, script or aopworkflow.
  --description
    optional    string    body    The description, display only
  --name
    optional    string    body    The name, display only
  --sort_order
    optional    string    body    sort_order
```

## 请求示例

1. 执行 `hcloud SA UpdatePlaybookAction/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SA UpdatePlaybookAction/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action_id": "value",
    "action_type": "value",
    "description": "value",
    "name": "value",
    "sort_order": "value"
  },
  "path": {
    "action_id": "value",
    "project_id": "value",
    "version_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SA UpdatePlaybookAction/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    Error code
  data
    string    -
  data.action_id
    string    action id
  data.action_type
    string    Type of action, aopworkflow, Script, Task and so on.
  data.description
    string    The description, display only
  data.id
    string    Id value
  data.name
    string    The name, display only
  data.playbook_id
    string    剧本ID
  data.playbook_version_id
    string    剧本版本ID
  data.project_id
    string    project_id
  data.sort_order
    integer    sort_order
  message
    string    Error message
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "SOAR.0000",
  "data": {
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
