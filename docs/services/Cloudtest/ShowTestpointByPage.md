# ShowTestpointByPage

根据条件分页获取测试点对象V2

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/testpoints/page`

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
    optional    integer    body    -
  --params.mindmap_id
    optional    string    body    -
  --params.node_id
    optional    string    body    -
  --params.offset
    optional    integer    body    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ShowTestpointByPage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ShowTestpointByPage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "params": {
      "deleted": "string",
      "limit": 0,
      "mindmap_id": "string",
      "node_id": "string",
      "offset": 0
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
hcloud Cloudtest ShowTestpointByPage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    -
  data.limit
    integer    -
  data.list.[N].app
    string    app
  data.list.[N].create_time
    string    创建时间
  data.list.[N].creator_name
    string    创建人名称
  data.list.[N].creator_num
    string    创建人工号
  data.list.[N].delete_time
    string    删除时间
  data.list.[N].deleted
    string    逻辑删除字段
  data.list.[N].group_id
    string    分组id
  data.list.[N].id
    string    id 主键
  data.list.[N].mindmap_id
    string    脑图id
  data.list.[N].name
    string    名称
  data.list.[N].node_id
    string    节点id
  data.list.[N].requirement_id
    string    需求id
  data.list.[N].requirement_name
    string    需求名称
  data.list.[N].service_id
    string    服务id
  data.list.[N].status
    string    状态
  data.list.[N].status_type
    string    状体类型
  data.list.[N].tc_counts
    string    tc数量
  data.list.[N].test_cases
    string    测试用例
  data.list.[N].update_name
    string    更新人名称
  data.list.[N].update_num
    string    更新人工号
  data.list.[N].update_time
    string    更新时间
  data.list.[N].version
    string    版本
  data.offset
    integer    -
  data.pages
    integer    -
  data.size
    integer    -
  data.total
    integer    -
  message
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"code\": \"success\",\n  \"data\": {\n    \"total\": 1,\n    \"list\": [\n      {\n        \"id\": \"4576C33C85974D6598EF52F577337585\",\n        \"name\": \"子主题\",\n        \"status\": null,\n        \"deleted\": \"no\",\n        \"app\": null,\n        \"version\": null,\n        \"create_time\": \"2024/06/21 10:27:23 GMT+08:00\",\n        \"creator_name\": \"hehe lwx1开发人员21\",\n        \"creator_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n        \"updator_name\": \"--\",\n        \"updator_num\": null,\n        \"update_name\": \"hehe lwx1开发人员21\",\n        \"update_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n        \"update_time\": \"2024/06/24 14:22:52 GMT+08:00\",\n        \"project_id\": \"fb07002bf4ae4317a855b590a86a52e0\",\n        \"mindmap_id\": \"e8d050841fb14263b1a92399ba140c63\",\n        \"node_id\": \"C777737A806F4811A99883BC69ACFADD\",\n        \"test_cases\": null,\n        \"tc_counts\": null,\n        \"status_type\": null,\n        \"requirement_id\": null,\n        \"requirement_name\": null,\n        \"group_id\": null,\n        \"service_id\": null,\n        \"delete_time\": null,\n        \"status_update_time\": null\n      }\n    ],\n    \"offset\": 1,\n    \"limit\": 10,\n    \"pages\": 1,\n    \"size\": 1\n  },\n  \"message\": null\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "string",
  "data": {
    "limit": 0,
    "list": [
      {
        "app": "string",
        "create_time": "string",
        "creator_name": "string",
        "creator_num": "string",
        "delete_time": "string",
        "deleted": "string",
        "group_id": "string",
        "id": "string",
        "mindmap_id": "string",
        "name": "string",
        "node_id": "string",
        "requirement_id": "string",
        "requirement_name": "string",
        "service_id": "string",
        "status": "string",
        "status_type": "string",
        "tc_counts": "string",
        "test_cases": "string",
        "update_name": "string",
        "update_num": "string",
        "update_time": "string",
        "version": "string"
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
        "app": "string",
        "create_time": "string",
        "creator_name": "string",
        "creator_num": "string",
        "delete_time": "string",
        "deleted": "string",
        "group_id": "string",
        "id": "string",
        "mindmap_id": "string",
        "name": "string",
        "node_id": "string",
        "requirement_id": "string",
        "requirement_name": "string",
        "service_id": "string",
        "status": "string",
        "status_type": "string",
        "tc_counts": "string",
        "test_cases": "string",
        "update_name": "string",
        "update_num": "string",
        "update_time": "string",
        "version": "string"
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
        "app": "string",
        "create_time": "string",
        "creator_name": "string",
        "creator_num": "string",
        "delete_time": "string",
        "deleted": "string",
        "group_id": "string",
        "id": "string",
        "mindmap_id": "string",
        "name": "string",
        "node_id": "string",
        "requirement_id": "string",
        "requirement_name": "string",
        "service_id": "string",
        "status": "string",
        "status_type": "string",
        "tc_counts": "string",
        "test_cases": "string",
        "update_name": "string",
        "update_num": "string",
        "update_time": "string",
        "version": "string"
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
        "app": "string",
        "create_time": "string",
        "creator_name": "string",
        "creator_num": "string",
        "delete_time": "string",
        "deleted": "string",
        "group_id": "string",
        "id": "string",
        "mindmap_id": "string",
        "name": "string",
        "node_id": "string",
        "requirement_id": "string",
        "requirement_name": "string",
        "service_id": "string",
        "status": "string",
        "status_type": "string",
        "tc_counts": "string",
        "test_cases": "string",
        "update_name": "string",
        "update_num": "string",
        "update_time": "string",
        "version": "string"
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
        "app": "string",
        "create_time": "string",
        "creator_name": "string",
        "creator_num": "string",
        "delete_time": "string",
        "deleted": "string",
        "group_id": "string",
        "id": "string",
        "mindmap_id": "string",
        "name": "string",
        "node_id": "string",
        "requirement_id": "string",
        "requirement_name": "string",
        "service_id": "string",
        "status": "string",
        "status_type": "string",
        "tc_counts": "string",
        "test_cases": "string",
        "update_name": "string",
        "update_num": "string",
        "update_time": "string",
        "version": "string"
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
