# ShowAssetTree

获取资产树列表

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/asset-tree/{{asset_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --asset_id
    required    string    path    资产库ID
```

## 请求示例

```bash
hcloud Cloudtest ShowAssetTree --cli-profile=profileName --project_id=value --asset_id=value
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
"{\n  \"code\": \"success\",\n  \"data\": [\n    {\n      \"id\": \"8485403ee3fe4c4b8b3b6e5c5d485d2d\",\n      \"name\": \"2222\",\n      \"project_id\": \"fb07002bf4ae4317a855b590a86a52e0\",\n      \"create_time\": \"2024/06/24 10:02:44 GMT+08:00\",\n      \"creator_name\": \"devcloud_testman_lwx613414_01\",\n      \"creator_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n      \"update_name\": \"devcloud_testman_lwx613414_01\",\n      \"update_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n      \"update_time\": \"2024/06/24 10:25:06 GMT+08:00\",\n      \"asset_id\": \"15c756617a414599b46f7923405b788a\",\n      \"parent_id\": \"9a848d46c5fe4a19a6ee6d00b0b1184e\",\n      \"factor_cnt\": 6\n    },\n    {\n      \"id\": \"9a848d46c5fe4a19a6ee6d00b0b1184e\",\n      \"name\": \"因子库\",\n      \"project_id\": \"fb07002bf4ae4317a855b590a86a52e0\",\n      \"create_time\": \"2024/06/24 10:02:44 GMT+08:00\",\n      \"creator_name\": \"devcloud_testman_lwx613414_01\",\n      \"creator_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n      \"update_name\": null,\n      \"update_num\": null,\n      \"update_time\": null,\n      \"asset_id\": \"15c756617a414599b46f7923405b788a\",\n      \"parent_id\": \"-1\",\n      \"factor_cnt\": 6\n    }\n  ],\n  \"message\": null\n}"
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
