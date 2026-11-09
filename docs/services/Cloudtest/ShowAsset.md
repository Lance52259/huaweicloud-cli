# ShowAsset

获取资产列表

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/asset`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud Cloudtest ShowAsset --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    -
  data.[N].id
    string    -
  data.[N].name
    string    -
  data.[N].project_id
    string    -
  data.[N].create_time
    string    -
  data.[N].creator_name
    string    -
  data.[N].creator_num
    string    -
  data.[N].update_name
    string    -
  data.[N].update_num
    string    -
  data.[N].update_time
    string    -
  message
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"code\": \"success\",\n  \"data\": [\n    {\n      \"id\": \"15c756617a414599b46f7923405b788a\",\n      \"name\": \"因子库\",\n      \"project_id\": \"fb07002bf4ae4317a855b590a86a52e0\",\n      \"create_time\": \"2024/06/24 10:02:44 GMT+08:00\",\n      \"creator_name\": \"devcloud_testman_lwx613414_01\",\n      \"creator_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n      \"update_name\": null,\n      \"update_num\": null,\n      \"update_time\": null\n    }\n  ],\n  \"message\": null\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "string",
  "data": [
    {
      "create_time": "string",
      "creator_name": "string",
      "creator_num": "string",
      "id": "string",
      "name": "string",
      "project_id": "string",
      "update_name": "string",
      "update_num": "string",
      "update_time": "string"
    }
  ],
  "message": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "code": "string",
  "data": [
    {
      "create_time": "string",
      "creator_name": "string",
      "creator_num": "string",
      "id": "string",
      "name": "string",
      "project_id": "string",
      "update_name": "string",
      "update_num": "string",
      "update_time": "string"
    }
  ],
  "message": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "code": "string",
  "data": [
    {
      "create_time": "string",
      "creator_name": "string",
      "creator_num": "string",
      "id": "string",
      "name": "string",
      "project_id": "string",
      "update_name": "string",
      "update_num": "string",
      "update_time": "string"
    }
  ],
  "message": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "code": "string",
  "data": [
    {
      "create_time": "string",
      "creator_name": "string",
      "creator_num": "string",
      "id": "string",
      "name": "string",
      "project_id": "string",
      "update_name": "string",
      "update_num": "string",
      "update_time": "string"
    }
  ],
  "message": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
