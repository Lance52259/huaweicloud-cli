# ShowReviewByPage

根据条件分页获取评审对象V2

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/reviews/page`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --params.deleted
    optional    string    body    -
  --params.limit
    optional    integer    body    每页显示的条目数量，最大支持200条
  --params.mindmap_id
    optional    string    body    -
  --params.node_id
    optional    string    body    -
  --params.node_value
    optional    string    body    -
  --params.offset
    optional    integer    body    起始偏移量，表示从此偏移量开始查询，offset大于等于0，小于等于100000
  --params.status
    optional    string    body    -
  --params.type
    optional    string    body    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ShowReviewByPage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ShowReviewByPage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "params": {
      "deleted": "string",
      "limit": 10,
      "mindmap_id": "string",
      "node_id": "string",
      "node_value": "string",
      "offset": 1,
      "status": "string",
      "type": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ShowReviewByPage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    -
  data.total
    integer    -
  data.list.[N].charger
    string    名称
  data.list.[N].create_time
    string    创建时间
  data.list.[N].creator
    string    创建人
  data.list.[N].deleted
    string    是否删除
  data.list.[N].description
    string    描述
  data.list.[N].id
    string    id 主键
  data.list.[N].mindmap_id
    string    脑图id
  data.list.[N].node_id
    string    节点id
  data.list.[N].node_value
    string    节点值
  data.list.[N].status
    string    状态
  data.list.[N].type
    string    类型
  data.list.[N].update_time
    string    更新时间
  data.offset
    integer    -
  data.limit
    integer    -
  data.pages
    integer    -
  data.size
    integer    -
  message
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"code\": \"success\",\n  \"data\": {\n    \"total\": 1,\n    \"list\": [\n      {\n        \"id\": \"7e0f97f7ae3746ebbb3a4eae1902f2dc\",\n        \"charger\": \"hehe lwx1开发人员21\",\n        \"description\": \"123\",\n        \"status\": \"open\",\n        \"type\": \"一般\",\n        \"creator\": \"hehe lwx1开发人员21\",\n        \"deleted\": \"no\",\n        \"charger_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n        \"mindmap_id\": \"e8d050841fb14263b1a92399ba140c63\",\n        \"node_id\": \"C0DA4C5879874ED2A59C1569AB96E0A7\",\n        \"node_value\": \"子主题\",\n        \"creator_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n        \"project_id\": \"fb07002bf4ae4317a855b590a86a52e0\",\n        \"create_time\": \"2024/06/25 15:03:15 GMT+08:00\",\n        \"update_time\": \"2024/06/25 15:03:15 GMT+08:00\",\n        \"specified_closed_person\": null,\n        \"actual_closed_person\": null,\n        \"closed_desc\": null,\n        \"expect_close_time\": null,\n        \"closed_time\": null,\n        \"review_object_url\": null\n      }\n    ],\n    \"offset\": 1,\n    \"limit\": 10,\n    \"pages\": 1,\n    \"size\": 1\n  },\n  \"message\": null\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "string",
  "data": {
    "limit": 0,
    "list": [
      {
        "charger": "string",
        "create_time": "string",
        "creator": "string",
        "deleted": "string",
        "description": "string",
        "id": "string",
        "mindmap_id": "string",
        "node_id": "string",
        "node_value": "string",
        "status": "string",
        "type": "string",
        "update_time": "string"
      }
    ],
    "offset": 0,
    "pages": 0,
    "size": 0,
    "total": 0
  },
  "message": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "code": "string",
  "data": {
    "limit": 0,
    "list": [
      {
        "charger": "string",
        "create_time": "string",
        "creator": "string",
        "deleted": "string",
        "description": "string",
        "id": "string",
        "mindmap_id": "string",
        "node_id": "string",
        "node_value": "string",
        "status": "string",
        "type": "string",
        "update_time": "string"
      }
    ],
    "offset": 0,
    "pages": 0,
    "size": 0,
    "total": 0
  },
  "message": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "code": "string",
  "data": {
    "limit": 0,
    "list": [
      {
        "charger": "string",
        "create_time": "string",
        "creator": "string",
        "deleted": "string",
        "description": "string",
        "id": "string",
        "mindmap_id": "string",
        "node_id": "string",
        "node_value": "string",
        "status": "string",
        "type": "string",
        "update_time": "string"
      }
    ],
    "offset": 0,
    "pages": 0,
    "size": 0,
    "total": 0
  },
  "message": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "code": "string",
  "data": {
    "limit": 0,
    "list": [
      {
        "charger": "string",
        "create_time": "string",
        "creator": "string",
        "deleted": "string",
        "description": "string",
        "id": "string",
        "mindmap_id": "string",
        "node_id": "string",
        "node_value": "string",
        "status": "string",
        "type": "string",
        "update_time": "string"
      }
    ],
    "offset": 0,
    "pages": 0,
    "size": 0,
    "total": 0
  },
  "message": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "code": "string",
  "data": {
    "limit": 0,
    "list": [
      {
        "charger": "string",
        "create_time": "string",
        "creator": "string",
        "deleted": "string",
        "description": "string",
        "id": "string",
        "mindmap_id": "string",
        "node_id": "string",
        "node_value": "string",
        "status": "string",
        "type": "string",
        "update_time": "string"
      }
    ],
    "offset": 0,
    "pages": 0,
    "size": 0,
    "total": 0
  },
  "message": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
