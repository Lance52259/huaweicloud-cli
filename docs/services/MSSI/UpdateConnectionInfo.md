# UpdateConnectionInfo

修改连接配置内容

- 云服务：MSSI（MSSI）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/connections/{{connect_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connect_id
    required    string    path    ID of Connection
  --auth_config
    optional    object    body    -
  --auth_config_id
    optional    string    body    -
  --auth_dynamic
    optional    object    body    -
  --auth_id
    optional    string    body    -
  --auth_info
    optional    object    body    -
  --auth_key
    optional    string    body    -
  --auth_name
    optional    string    body    -
  --auth_prop
    optional    object    body    -
  --auth_type
    optional    string    body    -
  --cdm_params_config
    optional    object    body    -
  --connection_name
    optional    string    body    -
  --connector_id
    optional    string    body    -
  --connector_name
    optional    string    body    -
  --create_time
    optional    string    body    -
  --created_by
    optional    string    body    -
  --description
    optional    string    body    -
  --domain_id
    optional    string    body    -
  --host_config
    optional    object    body    -
  --id
    optional    string    body    -
  --is_open
    optional    integer    body    -
  --logo
    optional    string    body    -
  --project_id
    optional    string    body    -
  --status
    optional    string    body    -
  --type
    optional    string    body    -
  --updated_by
    optional    string    body    -
  --updated_time
    optional    string    body    -
  --user_id
    optional    string    body    -
```

## 请求示例

1. 执行 `hcloud MSSI UpdateConnectionInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MSSI UpdateConnectionInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auth_config": "value",
    "auth_config_id": "value",
    "auth_dynamic": "value",
    "auth_id": "value",
    "auth_info": "value",
    "auth_key": "value",
    "auth_name": "value",
    "auth_prop": "value",
    "auth_type": "value",
    "cdm_params_config": "value",
    "connection_name": "value",
    "connector_id": "value",
    "connector_name": "value",
    "create_time": "value",
    "created_by": "value",
    "description": "value",
    "domain_id": "value",
    "host_config": "value",
    "id": "value",
    "is_open": 1,
    "logo": "value",
    "project_id": "value",
    "status": "value",
    "type": "value",
    "updated_by": "value",
    "updated_time": "value",
    "user_id": "value"
  },
  "path": {
    "connect_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MSSI UpdateConnectionInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  res_code
    integer    状态码
  res_log
    string    成功信息
  res_msg
    string    成功信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "res_code": 200,
  "res_log": "success",
  "res_msg": "success"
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
