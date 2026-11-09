# CreateAssetTree

新增资产树节点

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/asset-tree/{{asset_id}}/{{parent_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --asset_id
    required    string    path    资产ID
  --parent_id
    required    string    path    父目录ID
  --params.asset_id
    optional    string    body    -
  --params.create_time
    optional    string    body    -
  --params.creator_name
    optional    string    body    -
  --params.creator_num
    optional    string    body    -
  --params.factor_cnt
    optional    integer    body    -
  --params.id
    optional    string    body    -
  --params.name
    optional    string    body    -
  --params.parent_id
    optional    string    body    -
  --params.project_id
    optional    string    body    -
  --params.update_name
    optional    string    body    -
  --params.update_num
    optional    string    body    -
  --params.update_time
    optional    string    body    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest CreateAssetTree --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest CreateAssetTree --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "params": {
      "asset_id": "string",
      "create_time": "string",
      "creator_name": "string",
      "creator_num": "string",
      "factor_cnt": 0,
      "id": "string",
      "name": "string",
      "parent_id": "string",
      "project_id": "string",
      "update_name": "string",
      "update_num": "string",
      "update_time": "string"
    }
  },
  "path": {
    "asset_id": "value",
    "parent_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest CreateAssetTree --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  code
    string    -
  data
    object    -
  message
    string    -
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
"{\n  \"code\": \"success\",\n  \"data\": {\n    \"id\": \"df2fc570bb494298b429ca3ef96c8346\",\n    \"name\": \"阿巴阿巴\",\n    \"project_id\": \"fb07002bf4ae4317a855b590a86a52e0\",\n    \"create_time\": \"2024/07/27 09:20:15 GMT+08:00\",\n    \"creator_name\": \"devcloud_testman_lwx613414_01\",\n    \"creator_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n    \"update_name\": null,\n    \"update_num\": null,\n    \"update_time\": null,\n    \"asset_id\": \"f114a8bb4ffb4a38942ada5482dba017\",\n    \"parent_id\": \"cbc78d1af93a4edd8a513b9c6e428eb0\",\n    \"factor_cnt\": 0\n  },\n  \"message\": null\n}"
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
