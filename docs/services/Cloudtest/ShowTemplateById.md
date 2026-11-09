# ShowTemplateById

获取模板V2

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/templates/{{id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    模板ID
```

## 请求示例

```bash
hcloud Cloudtest ShowTemplateById --cli-profile=profileName --project_id=value --id=value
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
"{\n  \"code\": \"success\",\n  \"data\": {\n    \"id\": \"c6a480ae11ab46dba378af06a210c87b\",\n    \"app\": null,\n    \"description\": \"\",\n    \"mindmap\": \"{\\\"root\\\":{\\\"id\\\":\\\"4e8656bfa9504ebc887ffbf44950cbda\\\",\\\"text\\\":\\\"思维导图\\\",\\\"layout\\\":\\\"map\\\",\\\"shape\\\":\\\"box\\\",\\\"children\\\":[{\\\"id\\\":\\\"954AE7BA719B4677B091B4B98E756ED8\\\",\\\"text\\\":\\\"子主题\\\",\\\"side\\\":\\\"right\\\",\\\"sceneId\\\":\\\"ab419f65c9394ef69d78ded5e43f7c61\\\",\\\"children\\\":[{\\\"id\\\":\\\"D9819417CF984B76BCF024F60C9928DE\\\",\\\"text\\\":\\\"子主题\\\",\\\"testPoint\\\":{\\\"id\\\":\\\"ad94311401e44500a4134b2659a37148\\\"},\\\"children\\\":[{\\\"id\\\":\\\"FA630CB2E949411FA1C1BA3E0C58EC8E\\\",\\\"text\\\":\\\"子主题\\\",\\\"condition\\\":\\\"Y\\\"}]}]},{\\\"id\\\":\\\"46F1E4227F0D46B6B31A80662BE9A437\\\",\\\"text\\\":\\\"子主题\\\",\\\"side\\\":\\\"left\\\"},{\\\"id\\\":\\\"27E5ED7A82F54E509A6C1744BB7419A3\\\",\\\"text\\\":\\\"子主题\\\",\\\"side\\\":\\\"right\\\",\\\"children\\\":[{\\\"id\\\":\\\"3FF3034D708748E6B91DD8BF294425E9\\\",\\\"text\\\":\\\"子主题\\\"}]}]}}\",\n    \"name\": \"123132\",\n    \"is_default\": null,\n    \"use_times\": null,\n    \"product_name\": null,\n    \"product_id\": null,\n    \"create_time\": \"2024/06/18 14:02:56 GMT+08:00\",\n    \"creator_name\": \"devcloud_testman_lwx613414_01\",\n    \"creator_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n    \"update_time\": \"2024/07/08 10:50:19 GMT+08:00\",\n    \"project_id\": \"fb07002bf4ae4317a855b590a86a52e0\"\n  },\n  \"message\": null\n}"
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
