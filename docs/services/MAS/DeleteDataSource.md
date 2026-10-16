# DeleteDataSource

删除数据源

- 云服务：MAS（MAS）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/namespaces/{{namespace_id}}/data-sources/{{id}}`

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
```

## 请求示例

```bash
hcloud MAS DeleteDataSource --cli-profile=profileName --project_id=value --id=value --namespace_id=value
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
  key_hash
    string    -
  multiActiveZone.availableZone.[N]
    array<string>    -
  multiActiveZone.created_date
    string    -
  multiActiveZone.description
    string    -
  multiActiveZone.id
    string    -
  multiActiveZone.master
    boolean    -
  multiActiveZone.name
    string    -
  multiActiveZone.namespaceId
    string    -
  multiActiveZone.region
    string    -
  multiActiveZone.regionName
    string    -
  multiActiveZone.spec
    object    -
  multiActiveZone.type
    integer    -
  multiActiveZone.updated_date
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
  spec.password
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
  "key_hash": "string",
  "multiActiveZone": {
    "availableZone": [
      "string"
    ],
    "created_date": "string",
    "description": "string",
    "id": "string",
    "master": true,
    "name": "string",
    "namespaceId": "string",
    "region": "string",
    "regionName": "string",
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
    "password": "string",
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
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "requestId": "string"
}
```
### 错误响应示例（HTTP 405）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "requestId": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
