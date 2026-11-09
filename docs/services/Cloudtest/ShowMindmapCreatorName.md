# ShowMindmapCreatorName

获取脑图创建人V2

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/mindmap-creator-name`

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
hcloud Cloudtest ShowMindmapCreatorName --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    接口调用错误码
  data
    object    接口调用返回体
  message
    string    接口调用错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"code\": \"success\",\n  \"data\": {\n    \"updater_num_list\": {\n      \"e8ad9e7478c94f4eaf90d5a379af9cb1\": \"lwx1开发人员21\"\n    },\n    \"updater_name_list\": {\n      \"devcloud_testman_lwx613414_01\": \"lwx1开发人员21\"\n    },\n    \"creator_num_list\": {\n      \"e8ad9e7478c94f4eaf90d5a379af9cb1\": \"lwx1开发人员21\"\n    },\n    \"creator_name_list\": {\n      \"devcloud_testman_lwx613414_01\": \"lwx1开发人员21\"\n    }\n  },\n  \"message\": null\n}"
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
