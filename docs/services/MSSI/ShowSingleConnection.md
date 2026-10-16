# ShowSingleConnection

查询单个连接

- 云服务：MSSI（MSSI）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/connections/{{connect_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connect_id
    required    string    path    ID of Connection
```

## 请求示例

```bash
hcloud MSSI ShowSingleConnection --cli-profile=profileName --project_id=value --connect_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  auth_config
    object    -
  auth_config_id
    string    -
  auth_dynamic
    object    -
  auth_id
    string    -
  auth_info
    object    -
  auth_key
    string    -
  auth_name
    string    -
  auth_prop
    object    -
  auth_type
    string    -
  cdm_params_config
    object    -
  connection_name
    string    -
  connector_id
    string    -
  connector_name
    string    -
  create_time
    string    -
  created_by
    string    -
  description
    string    -
  domain_id
    string    -
  host_config
    object    -
  id
    string    -
  is_open
    integer    -
  logo
    string    -
  project_id
    string    -
  status
    string    -
  type
    string    -
  updated_by
    string    -
  updated_time
    string    -
  user_id
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auth_config": {},
  "auth_config_id": "string",
  "auth_dynamic": {},
  "auth_id": "string",
  "auth_info": {},
  "auth_key": "string",
  "auth_name": "string",
  "auth_prop": {},
  "auth_type": "string",
  "cdm_params_config": {},
  "connection_name": "string",
  "connector_id": "string",
  "connector_name": "string",
  "create_time": "string",
  "created_by": "string",
  "description": "string",
  "domain_id": "string",
  "host_config": {},
  "id": "string",
  "is_open": 0,
  "logo": "string",
  "project_id": "string",
  "status": "string",
  "type": "string",
  "updated_by": "string",
  "updated_time": "string",
  "user_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "500",
  "error_msg": "failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
