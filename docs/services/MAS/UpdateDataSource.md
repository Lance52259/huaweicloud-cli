# UpdateDataSource

更新数据源

- 云服务：MAS（MAS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/namespaces/{{namespace_id}}/data-sources/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    id
  --namespace_id
    required    string    path    -
  --description
    optional    string    body    -
  --id
    optional    string    body    -
  --multi_active_zone_id
    optional    string    body    -
  --name
    optional    string    body    -
  --namespace_id
    optional    string    body    -
  --spec.db_name
    optional    string    body    -
  --spec.instance_id
    optional    string    body    -
  --spec.instance_name
    optional    string    body    -
  --spec.instance_type
    optional    string    body    -
  --spec.password
    optional    string    body    -
  --spec.servers.[N].host
    optional    string    body    -
  --spec.servers.[N].port
    optional    integer    body    -
  --spec.username
    optional    string    body    -
  --type
    optional    string    body    -
```

## 请求示例

1. 执行 `hcloud MAS UpdateDataSource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MAS UpdateDataSource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "id": "value",
    "multi_active_zone_id": "value",
    "name": "value",
    "namespace_id": "value",
    "spec": {
      "db_name": "value",
      "instance_id": "value",
      "instance_name": "value",
      "instance_type": "value",
      "password": "value",
      "servers": [
        {
          "host": "value",
          "port": 1
        }
      ],
      "username": "value"
    },
    "type": "value"
  },
  "path": {
    "id": "value",
    "namespace_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MAS UpdateDataSource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  created_date
    string    -
  deletedDate
    string    -
  description
    string    -
  id
    string    -
  multi_active_zone.available_zone.[N]
    array<string>    -
  multi_active_zone.created_date
    string    -
  multi_active_zone.description
    string    -
  multi_active_zone.id
    string    -
  multi_active_zone.is_master
    boolean    -
  multi_active_zone.name
    string    -
  multi_active_zone.namespace_id
    string    -
  multi_active_zone.region
    string    -
  multi_active_zone.region_name
    string    -
  multi_active_zone.spec
    object    -
  multi_active_zone.type
    integer    -
  multi_active_zone.updated_date
    string    -
  multi_active_zone_id
    string    -
  name
    string    -
  namespace_id
    string    -
  spec.db_name
    string    -
  spec.instance_id
    string    -
  spec.instance_name
    string    -
  spec.instance_type
    string    -
  spec.servers.[N].host
    string    -
  spec.servers.[N].port
    integer    -
  spec.username
    string    -
  type
    string    -
  updated_date
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_date": "string",
  "deletedDate": "string",
  "description": "string",
  "id": "string",
  "multi_active_zone": {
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
  },
  "multi_active_zone_id": "string",
  "name": "string",
  "namespace_id": "string",
  "spec": {
    "db_name": "string",
    "instance_id": "string",
    "instance_name": "string",
    "instance_type": "string",
    "servers": [
      {
        "host": "string",
        "port": 0
      }
    ],
    "username": "string"
  },
  "type": "string",
  "updated_date": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
