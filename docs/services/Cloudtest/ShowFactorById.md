# ShowFactorById

根据id获取因子

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/factor/{{id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    因子ID
```

## 请求示例

```bash
hcloud Cloudtest ShowFactorById --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    -
  data
    object    -
  message
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"code\": \"success\",\n  \"data\": {\n    \"id\": \"FA3A4F12F07B4185B04E4DAB3CAF1046\",\n    \"name\": \"子主题\",\n    \"number\": \"\",\n    \"type\": \"Data\",\n    \"description\": null,\n    \"note\": null,\n    \"precondition\": null,\n    \"project_id\": \"fb07002bf4ae4317a855b590a86a52e0\",\n    \"create_time\": \"2024/06/25 17:00:44 GMT+08:00\",\n    \"creator_name\": \"devcloud_testman_lwx613414_01\",\n    \"creator_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n    \"update_name\": \"devcloud_testman_lwx613414_01\",\n    \"update_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n    \"update_time\": \"2024/06/25 17:06:53 GMT+08:00\",\n    \"mindmap_id\": \"22ca5fb98fe246a7ba19241dcf6924da\",\n    \"asset_id\": null,\n    \"source_id\": \"\",\n    \"parent_id\": null,\n    \"mindmap_node_id\": \"2B705DDF7F6349C693FC79711054530D\",\n    \"testpoint_id\": null,\n    \"data_type\": \"String\",\n    \"operation_and_expected_result\": null,\n    \"valid_values\": \"[\\\"1\\\"]\",\n    \"invalid_values\": \"[\\\"2\\\"]\"\n  },\n  \"message\": null\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "string",
  "data": {},
  "message": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "code": "string",
  "data": {},
  "message": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "code": "string",
  "data": {},
  "message": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "code": "string",
  "data": {},
  "message": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
