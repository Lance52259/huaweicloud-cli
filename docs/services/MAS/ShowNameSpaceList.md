# ShowNameSpaceList

查询命名空间列表

- 云服务：MAS（MAS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/namespaces`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    企业项目ID
  --is_used
    optional    string    query    是否已被使用   true  ：是   false  ：否
  --limit
    optional    string    query    每页显示的条目数量
  --name
    optional    string    query    命名空间名称
  --offset
    optional    string    query    偏移量
  --type
    optional    string    query    多活类型，1：同城多活，2：异地多活
```

## 请求示例

1. 执行 `hcloud MAS ShowNameSpaceList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MAS ShowNameSpaceList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "is_used": "value",
    "limit": "value",
    "name": "value",
    "offset": "value",
    "type": "value"
  }
}
```

```bash
hcloud MAS ShowNameSpaceList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].created_date
    string    -
  [N].data_sync_statistics.abnormal_count
    integer    -
  [N].data_sync_statistics.running_count
    integer    -
  [N].data_sync_statistics.type_two_way_count
    integer    -
  [N].data_sync_statistics.type_unidirectional_count
    integer    -
  [N].datasource_statistics.count
    integer    -
  [N].datasource_statistics.mysql_count
    integer    -
  [N].description
    string    -
  [N].enterprise_project_id
    string    -
  [N].id
    string    -
  [N].is_used
    boolean    -
  [N].multi_active_zone.[N].available_zone.[N]
    array<string>    -
  [N].multi_active_zone.[N].created_date
    string    -
  [N].multi_active_zone.[N].description
    string    -
  [N].multi_active_zone.[N].id
    string    -
  [N].multi_active_zone.[N].is_master
    boolean    -
  [N].multi_active_zone.[N].name
    string    -
  [N].multi_active_zone.[N].namespace_id
    string    -
  [N].multi_active_zone.[N].region
    string    -
  [N].multi_active_zone.[N].region_name
    string    -
  [N].multi_active_zone.[N].spec
    object    -
  [N].multi_active_zone.[N].type
    integer    -
  [N].multi_active_zone.[N].updated_date
    string    -
  [N].name
    string    -
  [N].project_id
    string    -
  [N].tenant_id
    string    -
  [N].type
    integer    -
  [N].updated_date
    string    -
  [N].user_id
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "created_date": "string",
    "data_sync_statistics": {
      "abnormal_count": 0,
      "running_count": 0,
      "type_two_way_count": 0,
      "type_unidirectional_count": 0
    },
    "datasource_statistics": {
      "count": 0,
      "mysql_count": 0
    },
    "description": "string",
    "enterprise_project_id": "string",
    "id": "string",
    "is_used": true,
    "multi_active_zone": [
      {
        "available_zone": [
          "string"
        ],
        "created_date": "string",
        "description": "string",
        "id": "string",
        "is_master": true,
        "name": "string",
        "namespace_id": "string",
        "region": "string",
        "region_name": "string",
        "spec": {},
        "type": 0,
        "updated_date": "string"
      }
    ],
    "name": "string",
    "project_id": "string",
    "tenant_id": "string",
    "type": 0,
    "updated_date": "string",
    "user_id": "string"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
