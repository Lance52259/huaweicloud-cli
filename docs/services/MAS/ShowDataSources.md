# ShowDataSources

查询数据源列表

- 云服务：MAS（MAS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/namespaces/{{namespace_id}}/data-sources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --namespace_id
    required    string    path    -
  --limit
    optional    integer    query    每页显示的条目数量
  --offset
    optional    integer    query    偏移量
```

## 请求示例

```bash
hcloud MAS ShowDataSources --cli-profile=profileName --project_id=value --namespace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    -
  data.[N].created_date
    string    -
  data.[N].deletedDate
    string    -
  data.[N].description
    string    -
  data.[N].id
    string    -
  data.[N].multi_active_zone.available_zone.[N]
    array<string>    -
  data.[N].multi_active_zone.created_date
    string    -
  data.[N].multi_active_zone.description
    string    -
  data.[N].multi_active_zone.id
    string    -
  data.[N].multi_active_zone.is_master
    boolean    -
  data.[N].multi_active_zone.name
    string    -
  data.[N].multi_active_zone.namespace_id
    string    -
  data.[N].multi_active_zone.region
    string    -
  data.[N].multi_active_zone.region_name
    string    -
  data.[N].multi_active_zone.spec
    object    -
  data.[N].multi_active_zone.type
    integer    -
  data.[N].multi_active_zone.updated_date
    string    -
  data.[N].multi_active_zone_id
    string    -
  data.[N].name
    string    -
  data.[N].namespace_id
    string    -
  data.[N].spec.db_name
    string    -
  data.[N].spec.instance_id
    string    -
  data.[N].spec.instance_name
    string    -
  data.[N].spec.instance_type
    string    -
  data.[N].spec.servers.[N].host
    string    -
  data.[N].spec.servers.[N].port
    integer    -
  data.[N].spec.username
    string    -
  data.[N].type
    string    -
  data.[N].updated_date
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "data": [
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
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
