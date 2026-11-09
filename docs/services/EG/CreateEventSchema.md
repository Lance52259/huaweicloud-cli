# CreateEventSchema

创建自定义事件模型

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/schemas`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --compatibility
    required    string    body    事件模型兼容性
  --definition
    required    string    body    事件模型内容定义
  --name
    required    string    body    事件模型名称，租户下唯一，由字母、数字、点、下划线和中划线组成，必须字母或数字开头
  --description
    optional    string    body    事件模型描述
  --format
    optional    string    body    schema内容格式
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EG CreateEventSchema --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EG CreateEventSchema --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "compatibility": "NONE",
    "definition": "{\"$schema\": \"http://json-schema.org/draft-06/schema#\",\"title\": \"fileUpload\",\"definitions\": {\"fileUpload\": {\"properties\": {\"fileName\": {\"type\": \"string\"},\"fileSize\": {\"type\": \"integer\"}},\"required\": [\"foo\",\"bar\"],\"type\": \"object\"}},\"properties\": {\"specversion\": {\"type\": \"string\"},\"id\": {\"type\": \"string\"},\"type\": {\"type\": \"string\"},\"source\": {\"type\": \"string\"},\"subject\": {\"type\": \"string\"},\"datacontenttype\": {\"type\": \"string\"},\"dataschema\": {\"type\": \"string\"},\"time\": {\"format\": \"date-time\",\"type\": \"string\"},\"data\": {\"$ref\": \"#/definitions/fileUpload\"}},\"required\": [\"id\",\"source\",\"time\",\"type\",\"specversion\"],\"type\": \"object\"}",
    "description": "文件上传事件模型定义",
    "format": "OPENAPI_3_0",
    "name": "file.upload"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EG CreateEventSchema --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    事件模型ID
  name
    string    事件模型名称，租户下唯一
  description
    string    事件模型描述
  compatibility
    string    事件模型兼容性
  provider_type
    string    提供方类型，OFFICIAL：官方事件源；CUSTOM：自定义事件源
  format
    string    事件模型格式
  number_of_versions
    integer    事件模型版本数
  created_time
    string    创建时间
  updated_time
    string    更新时间
  version
    integer    事件模型当前版本号
  definition
    string    事件模型内容定义
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "compatibility": "NONE",
  "created_time": "2021-12-09 09:00:00",
  "definition": "{\"$schema\": \"http://json-schema.org/draft-06/schema#\",\"title\": \"fileUpload\",\"definitions\": {\"fileUpload\": {\"properties\": {\"fileName\": {\"type\": \"string\"},\"fileSize\": {\"type\": \"integer\"}},\"required\": [\"foo\",\"bar\"],\"type\": \"object\"}},\"properties\": {\"specversion\": {\"type\": \"string\"},\"id\": {\"type\": \"string\"},\"type\": {\"type\": \"string\"},\"source\": {\"type\": \"string\"},\"subject\": {\"type\": \"string\"},\"datacontenttype\": {\"type\": \"string\"},\"dataschema\": {\"type\": \"string\"},\"time\": {\"format\": \"date-time\",\"type\": \"string\"},\"data\": {\"$ref\": \"#/definitions/fileUpload\"}},\"required\": [\"id\",\"source\",\"time\",\"type\",\"specversion\"],\"type\": \"object\"}",
  "description": "文件上传事件模型定义",
  "format": "OPENAPI_3_0",
  "id": "2a0ee4f2-78a4-4122-80af-7455e37f64ee",
  "name": "file.upload",
  "number_of_versions": 1,
  "provider_type": "CUSTOM",
  "updated_time": "2021-12-09 09:00:00",
  "version": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
