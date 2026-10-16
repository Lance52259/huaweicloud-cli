# ListDataobjectRelation

List Dataobject Relation

- 云服务：SA（SA）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/{{dataclass_type}}/{{data_object_id}}/{{related_dataclass_type}}/search`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --data_object_id
    required    string    path    ID of dataobject
  --dataclass_type
    required    string    path    type of dataclass
  --related_dataclass_type
    required    string    path    type of related dataclass
  --workspace_id
    required    string    path    ID of workspace
  --condition.conditions.[N].data.[N]
    optional    array<string>    body    search data
  --condition.conditions.[N].name
    optional    string    body    name
  --condition.logics.[N]
    optional    array<string>    body    conditions
  --from_date
    optional    string    body    search start time
  --limit
    optional    integer    body    limit
  --offset
    optional    integer    body    offset
  --order
    optional    string    body    order
  --sort_by
    optional    string    body    sortby
  --to_date
    optional    string    body    search end time
```

## 请求示例

1. 执行 `hcloud SA ListDataobjectRelation/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SA ListDataobjectRelation/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "condition": {
      "conditions": [
        {
          "data": [
            {}
          ],
          "name": "value"
        }
      ],
      "logics": [
        {}
      ]
    },
    "from_date": "value",
    "limit": 1,
    "offset": 1,
    "order": "value",
    "sort_by": "value",
    "to_date": "value"
  },
  "path": {
    "data_object_id": "value",
    "dataclass_type": "value",
    "project_id": "value",
    "related_dataclass_type": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SA ListDataobjectRelation/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    Id value
  data
    array    list of informations of dataobject
  data.content
    string    data
  data.create_time
    string    Create time
  data.dataclass_id
    string    dataclass id.
  data.id
    string    Id value
  data.name
    string    The name, display only
  data.project_id
    string    Project id value
  data.type
    string    SIMULATION,PLAYBOOK,MANUAL,INSTANCE,DATA_SOURCE
  data.update_time
    string    Update time
  limit
    integer    current page count
  message
    string    Error message
  offset
    integer    current page size
  total
    integer    tatal count
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
  "data": [
    {
      "content": "{type_business: \"攻击\",…}",
      "create_time": "2021-01-30T23:00:00Z+0800",
      "dataclass_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "name": "MyXXX",
      "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "type": "DATA_SOURCE",
      "update_time": "2021-01-30T23:00:00Z+0800"
    }
  ],
  "limit": 3,
  "message": "Error message",
  "offset": 10,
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
