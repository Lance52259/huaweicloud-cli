# DeleteDataobjectRelation

Delete Dataobject Relation

- 云服务：SA（SA）
- 接口版本：v2
- 请求方式：`DELETE /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/{{dataclass_type}}/{{data_object_id}}/{{related_dataclass_type}}`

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
  --ids.[N]
    optional    array<string>    body    search ids
```

## 请求示例

1. 执行 `hcloud SA DeleteDataobjectRelation/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SA DeleteDataobjectRelation/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ids": [
      {}
    ]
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
hcloud SA DeleteDataobjectRelation/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    Id value
  data
    string    -
  data.error_ids
    array    id list
  data.success_ids
    array    id list
  limit
    integer    current page count
  message
    string    Error message
  offset
    integer    current page size
  request_id
    string    Error message
  success
    boolean    Error message
  total
    integer    tatal count
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
  "data": {
    "error_ids": [
      "909494e3-558e-46b6-a9eb-07a8e18ca62f"
    ],
    "success_ids": [
      "909494e3-558e-46b6-a9eb-07a8e18ca62f"
    ]
  },
  "limit": 3,
  "message": "Error message",
  "offset": 10,
  "request_id": "Error message",
  "success": false,
  "total": 41
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
