# ListPlaybooks

List all playbooks.

- 云服务：SA（SA）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    ID of workspace
  --component_id
    optional    string    query    component id.
  --dataclass_name
    optional    string    query    数据类名称
  --description
    optional    string    query    剧本描述
  --enabled
    optional    boolean    query    是否启用
  --limit
    optional    integer    query    request limit size
  --name
    optional    string    query    剧本名称
  --offset
    optional    integer    query    request offset, from 0
  --search_txt
    optional    string    query    搜索关键字
```

## 请求示例

1. 执行 `hcloud SA ListPlaybooks/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SA ListPlaybooks/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "component_id": "value",
    "dataclass_name": "value",
    "description": "value",
    "enabled": true,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "search_txt": "value"
  }
}
```

```bash
hcloud SA ListPlaybooks/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    Error code
  data
    array    list of informations of playbook
  data.approve_role
    string    Role required for approve
  data.create_time
    string    Create time
  data.dataclass_id
    string    数据类ID
  data.dataclass_name
    string    数据类名称
  data.description
    string    The description, display only
  data.edit_role
    string    Role required for edit
  data.enabled
    boolean    If is enabled, false for disenabled, true for enabled
  data.id
    string    Id value
  data.name
    string    The name, display only
  data.owner_id
    string    Owner id
  data.project_id
    string    Project id value
  data.reject_version_id
    string    已驳回剧本版本ID
  data.unaudited_version_id
    string    待审核剧本版本ID
  data.update_time
    string    Update time
  data.user_role
    string    用户角色
  data.version
    string    version
  data.version_id
    string    version Id value
  data.workspace_id
    string    工作空间id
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
      "approve_role": "approve",
      "create_time": "2021-01-30T23:00:00Z+0800",
      "dataclass_id": "string",
      "dataclass_name": "string",
      "description": "This my XXXX",
      "edit_role": "editor",
      "enabled": true,
      "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "name": "MyXXX",
      "owner_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "reject_version_id": "string",
      "unaudited_version_id": "string",
      "update_time": "2021-01-30T23:00:00Z+0800",
      "user_role": "string",
      "version": "v1.1.1",
      "version_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "workspace_id": "string"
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
