# ShowMindmapBackupById

根据id获取脑图备份V2

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/mindmap-backups/{{id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    备份ID
```

## 请求示例

```bash
hcloud Cloudtest ShowMindmapBackupById --cli-profile=profileName --project_id=value --id=value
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
"{\n  \"code\": \"success\",\n  \"data\": {\n    \"id\": \"4822b31da013415ea25d87854b9351b8\",\n    \"mindmap\": \"{\\\"root\\\":{\\\"layout\\\":\\\"map\\\",\\\"shape\\\"....}\",\n    \"memo\": \"\",\n    \"type\": null,\n    \"create_time\": \"2024/07/25 10:05:57 GMT+08:00\",\n    \"creator_name\": \"devcloud_testman_lwx613414_01\",\n    \"creator_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n    \"updator_name\": null,\n    \"updator_num\": null,\n    \"update_name\": null,\n    \"update_num\": null,\n    \"update_time\": \"2024/07/25 10:05:57 GMT+08:00\",\n    \"bak_name\": \"111_1721873157503ee723ee3a34f4d37bf612633d67f56b5\",\n    \"mindmap_id\": \"e62e535a9d4349b394197e8b9f9bd151\",\n    \"project_id\": \"fb07002bf4ae4317a855b590a86a52e0\"\n  },\n  \"message\": null\n}"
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
