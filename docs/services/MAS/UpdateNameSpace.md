# UpdateNameSpace

更新命名空间

- 云服务：MAS（MAS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/namespaces/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    -
  --description
    optional    string    body    -
  --enterprise_project_id
    optional    string    body    -
  --id
    optional    string    body    -
  --multi_active_zone.[N].available_zone.[N]
    optional    array<string>    body    -
  --multi_active_zone.[N].description
    optional    string    body    -
  --multi_active_zone.[N].id
    optional    string    body    -
  --multi_active_zone.[N].is_master
    optional    boolean    body    -
  --multi_active_zone.[N].name
    optional    string    body    -
  --multi_active_zone.[N].namespace_id
    optional    string    body    -
  --multi_active_zone.[N].region
    optional    string    body    -
  --multi_active_zone.[N].region_name
    optional    string    body    -
  --multi_active_zone.[N].spec
    optional    object    body    -
  --multi_active_zone.[N].type
    optional    integer    body    -
  --name
    optional    string    body    -
  --project_id
    optional    string    body    -
  --tenant_id
    optional    string    body    -
  --type
    optional    integer    body    -
  --user_id
    optional    string    body    -
```

## 请求示例

1. 执行 `hcloud MAS UpdateNameSpace --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MAS UpdateNameSpace --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "enterprise_project_id": "value",
    "id": "value",
    "multi_active_zone": [
      {
        "available_zone": [
          {}
        ],
        "description": "value",
        "id": "value",
        "is_master": true,
        "name": "value",
        "namespace_id": "value",
        "region": "value",
        "region_name": "value",
        "spec": "value",
        "type": 1
      }
    ],
    "name": "value",
    "project_id": "value",
    "tenant_id": "value",
    "type": 1,
    "user_id": "value"
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MAS UpdateNameSpace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  created_date
    string    -
  data_sync_statistics.abnormal_count
    integer    -
  data_sync_statistics.running_count
    integer    -
  data_sync_statistics.type_two_way_count
    integer    -
  data_sync_statistics.type_unidirectional_count
    integer    -
  datasource_statistics.count
    integer    -
  datasource_statistics.mysql_count
    integer    -
  description
    string    -
  enterprise_project_id
    string    -
  id
    string    -
  is_used
    boolean    -
  multi_active_zone.[N].available_zone.[N]
    array<string>    -
  multi_active_zone.[N].created_date
    string    -
  multi_active_zone.[N].description
    string    -
  multi_active_zone.[N].id
    string    -
  multi_active_zone.[N].is_master
    boolean    -
  multi_active_zone.[N].name
    string    -
  multi_active_zone.[N].namespace_id
    string    -
  multi_active_zone.[N].region
    string    -
  multi_active_zone.[N].region_name
    string    -
  multi_active_zone.[N].spec
    object    -
  multi_active_zone.[N].type
    integer    -
  multi_active_zone.[N].updated_date
    string    -
  name
    string    -
  project_id
    string    -
  tenant_id
    string    -
  type
    integer    -
  updated_date
    string    -
  user_id
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
