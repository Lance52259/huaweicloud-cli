# CreateTemplate

保存模板V2

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/templates`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --params.description
    optional    string    body    描述
  --params.mindmap_id
    optional    string    body    脑图ID
  --params.name
    optional    string    body    脑图名称
```

## 请求示例

```bash
hcloud Cloudtest CreateTemplate --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  code
    string    错误码
  data.create_time
    string    创建时间
  data.creator_name
    string    创建人名称
  data.creator_num
    string    创建人工号
  data.description
    string    描述
  data.id
    string    id 主键
  data.is_default
    string    是否默认
  data.mindmap
    string    脑图json
  data.name
    string    名称
  data.update_time
    string    更新时间
  message
    string    错误信息
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
"{\n  \"code\": \"success\",\n  \"data\": {\n    \"id\": \"1e745657aa3f414f9934b8dfea1ebe45\",\n    \"app\": null,\n    \"description\": \"123\",\n    \"mindmap\": \"{\\\"root\\\":{\\\"layout\\\":\\\"map\\\",\\\"shape\\\":\\\"box\\\",\\\"id\\\":\\\"09d7cde4c26f4e81bf1173b90a0ff142\\\",\\\"text\\\":\\\"思维导图\\\"}}\",\n    \"name\": \"123\",\n    \"is_default\": null,\n    \"use_times\": null,\n    \"product_name\": null,\n    \"product_id\": null,\n    \"create_time\": \"2024/07/24 14:16:55 GMT+08:00\",\n    \"creator_name\": \"devcloud_testman_lwx613414_01\",\n    \"creator_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n    \"update_time\": null,\n    \"project_id\": \"fb07002bf4ae4317a855b590a86a52e0\"\n  },\n  \"message\": null\n}"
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
