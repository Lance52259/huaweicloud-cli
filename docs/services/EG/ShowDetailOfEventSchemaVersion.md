# ShowDetailOfEventSchemaVersion

查询事件模型指定版本详情

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/schemas/{{schema_id}}/versions/{{version}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --schema_id
    required    string    path    指定查询的事件模型ID
  --version
    required    integer    path    指定查询的事件模型版本号
```

## 请求示例

```bash
hcloud EG ShowDetailOfEventSchemaVersion --cli-profile=profileName --project_id=value --schema_id=value --version=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    事件模型版本ID
  schema_id
    string    事件模型ID
  version
    integer    事件模型版本号
  format
    string    事件模型格式
  created_time
    string    创建时间
  updated_time
    string    更新时间
  definition
    string    事件模型内容定义
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_time": "2021-12-09 09:00:00",
  "definition": "{\"$schema\": \"http://json-schema.org/draft-06/schema#\",\"title\": \"fileUpload\",\"definitions\": {\"fileUpload\": {\"properties\": {\"fileName\": {\"type\": \"string\"},\"fileSize\": {\"type\": \"integer\"}},\"required\": [\"foo\",\"bar\"],\"type\": \"object\"}},\"properties\": {\"specversion\": {\"type\": \"string\"},\"id\": {\"type\": \"string\"},\"type\": {\"type\": \"string\"},\"source\": {\"type\": \"string\"},\"subject\": {\"type\": \"string\"},\"datacontenttype\": {\"type\": \"string\"},\"dataschema\": {\"type\": \"string\"},\"time\": {\"format\": \"date-time\",\"type\": \"string\"},\"data\": {\"$ref\": \"#/definitions/fileUpload\"}},\"required\": [\"id\",\"source\",\"time\",\"type\",\"specversion\"],\"type\": \"object\"}",
  "format": "OPENAPI_3_0",
  "id": "6f70e150-f20c-4c22-85aa-78ceecd52b98",
  "schema_id": "2a0ee4f2-78a4-4122-80af-7455e37f64ee",
  "updated_time": "2021-12-09 09:00:00",
  "version": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
