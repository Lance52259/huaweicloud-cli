# ListIndicators

List all indicators

- 云服务：SA（SA）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/indicators/search`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    workspace id
  --from_date
    optional    string    query    起始时间
  --order
    optional    string    query    sort order, ASC, DESC.
  --to_date
    optional    string    query    结束时间
  --condition
    optional    string    body    search condition
  --dataclass_id
    optional    string    body    数据类ID
  --ids.[N]
    optional    array<string>    body    id list
  --limit
    optional    integer    body    request limit size
  --name
    optional    string    body    指标名称
  --offset
    optional    integer    body    request offset, from 0
  --sort_by
    optional    string    body    sort by property, create_time.
  --type
    optional    string    body    类型（SIMULATION,PLAYBOOK,MANUAL,INSTANCE,DATA_SOURCE）
```

## 请求示例

1. 执行 `hcloud SA ListIndicators/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SA ListIndicators/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "condition": "value",
    "dataclass_id": "value",
    "ids": [
      {}
    ],
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort_by": "value",
    "type": "value"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "from_date": "value",
    "order": "value",
    "to_date": "value"
  }
}
```

```bash
hcloud SA ListIndicators/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    Id value
  data
    array    list of informations of indicator
  data.create_time
    string    Create time
  data.data_object
    string    -
  data.data_object.indicator_type
    object    指标类型统计数据
  data.data_object.indicator_type.category
    string    category
  data.data_object.indicator_type.id
    string    id
  data.data_object.indicator_type.indicator_type
    string    indicator_type
  data.data_object.indicator_type.layoutId
    string    layoutId
  data.data_object.value
    string    值，如：ip url domain等
  data.dataclass
    string    -
  data.dataclass.id
    string    唯一标识ID
  data.dataclass.name
    string    唯一标识ID
  data.dataclass_id
    string    数据类ID
  data.id
    string    指标ID
  data.layout_id
    string    布局ID
  data.name
    string    指标名称
  data.project_id
    string    Project id value
  data.type
    string    类型（SIMULATION,PLAYBOOK,MANUAL,INSTANCE,DATA_SOURCE）
  data.update_time
    string    Update time
  data.workspace_id
    string    workspace id
  message
    string    Error message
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
      "create_time": "2021-01-30T23:00:00Z+0800",
      "data_object": {
        "indicator_type": "",
        "value": "ip"
      },
      "dataclass": {
        "id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
        "name": "名称"
      },
      "dataclass_id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
      "id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
      "layout_id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
      "name": "指标名称",
      "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "type": "DATA_SOURCE",
      "update_time": "2021-01-30T23:00:00Z+0800",
      "workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca620"
    }
  ],
  "message": "Error message",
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
