# ShowFactorByAssetId

根据目录查询因子

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/factor/{{id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    资产库ID
  --params.asset_id
    optional    string    body    -
  --params.creator_num
    optional    string    body    -
  --params.limit
    optional    integer    body    -
  --params.mindmap_id
    optional    string    body    -
  --params.mindmap_node_id
    optional    string    body    -
  --params.name
    optional    string    body    -
  --params.offset
    optional    integer    body    -
  --params.parent_node_ids.[N]
    optional    array<string>    body    -
  --params.testpoint_id
    optional    string    body    -
  --params.type
    optional    string    body    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ShowFactorByAssetId --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ShowFactorByAssetId --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "params": {
      "asset_id": "string",
      "creator_num": "string",
      "limit": 0,
      "mindmap_id": "string",
      "mindmap_node_id": "string",
      "name": "string",
      "offset": 0,
      "parent_node_ids": [
        {}
      ],
      "testpoint_id": "string",
      "type": "string"
    }
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ShowFactorByAssetId --cli-profile=profileName --cli-jsonInput=request.json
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
"{\n  \"code\": \"success\",\n  \"data\": {\n    \"total\": 1,\n    \"list\": [\n      {\n        \"id\": \"6ba2619ea41a4847a27eb403c5cf6cda\",\n        \"name\": \"ISO\",\n        \"number\": \"163366922493\",\n        \"type\": \"Data\",\n        \"description\": null,\n        \"note\": null,\n        \"precondition\": null,\n        \"project_id\": \"fb07002bf4ae4317a855b590a86a52e0\",\n        \"create_time\": \"2024/06/24 10:02:44 GMT+08:00\",\n        \"creator_name\": \"devcloud_testman_lwx613414_01\",\n        \"creator_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n        \"update_name\": null,\n        \"update_num\": null,\n        \"update_time\": null,\n        \"mindmap_id\": null,\n        \"asset_id\": \"15c756617a414599b46f7923405b788a\",\n        \"source_id\": null,\n        \"parent_id\": \"8485403ee3fe4c4b8b3b6e5c5d485d2d\",\n        \"mindmap_node_id\": null,\n        \"testpoint_id\": null,\n        \"data_type\": \"String\",\n        \"operation_and_expected_result\": null,\n        \"valid_values\": \"[\\\"自动\\\",\\\"100\\\",\\\"160\\\",\\\"200\\\",\\\"400\\\",\\\"600\\\"]\",\n        \"invalid_values\": null\n      }\n    ],\n    \"offset\": 1,\n    \"limit\": 15,\n    \"pages\": 1,\n    \"size\": 1\n  },\n  \"message\": null\n}"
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
### 错误响应示例（HTTP 403）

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
