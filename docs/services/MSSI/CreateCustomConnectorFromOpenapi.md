# CreateCustomConnectorFromOpenapi

新建自定义连接器(导入swagger方式)

- 云服务：MSSI（MSSI）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/connectors/custom-connectors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --api_config.name
    optional    string    body    资产名称
  --auth_content.auth_config
    optional    object    body    -
  --auth_content.auth_dynamic
    optional    object    body    -
  --auth_content.auth_info.{*}
    optional    string    body    -
  --auth_content.auth_prop
    optional    object    body    -
  --auth_content.auth_type
    optional    string    body    -
  --auth_content.cdm_params_config
    optional    object    body    -
  --auth_content.host_config
    optional    object    body    -
  --connector_created_type
    optional    string    body    -
  --connector_type
    optional    string    body    -
  --icon
    optional    string    body    logo base64编码
  --swagger
    optional    object    body    swagger文档，大文本
```

## 请求示例

1. 执行 `hcloud MSSI CreateCustomConnectorFromOpenapi --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MSSI CreateCustomConnectorFromOpenapi --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "api_config": {
      "name": "value"
    },
    "auth_content": {
      "auth_config": "value",
      "auth_dynamic": "value",
      "auth_info": {
        "{*}": "value"
      },
      "auth_prop": "value",
      "auth_type": "value",
      "cdm_params_config": "value",
      "host_config": "value"
    },
    "connector_created_type": "value",
    "connector_type": "value",
    "icon": "value",
    "swagger": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MSSI CreateCustomConnectorFromOpenapi --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  connector_version_id
    string    自定义连接器版本ID
  created_time
    string    创建时间
  description
    string    -
  id
    string    自定义连接器ID
  name
    string    自定义连接器名称
  updated_time
    string    修改时间
  version
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connector_version_id": "297e5dcc7c885182017c885186e20000",
  "created_time": "string",
  "description": "string",
  "id": "297e5dcc7c885182017c885186e20000",
  "name": "ERP连接器",
  "updated_time": "string",
  "version": "string"
}
```
### 成功响应示例（HTTP 201）

```json
{
  "connector_version_id": "297e5dcc7c885182017c885186e20000",
  "created_time": "string",
  "description": "string",
  "id": "297e5dcc7c885182017c885186e20000",
  "name": "ERP连接器",
  "updated_time": "string",
  "version": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "500",
  "error_msg": "failed"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "500",
  "error_msg": "failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
