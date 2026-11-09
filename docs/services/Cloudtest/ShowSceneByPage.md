# ShowSceneByPage

根据条件分页获取场景对象V2

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/scenes/page`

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

执行 `hcloud Cloudtest ShowSceneByPage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ShowSceneByPage --skeleton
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
hcloud Cloudtest ShowSceneByPage --cli-profile=profileName --cli-jsonInput=request.json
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
    string    是否删除
  data.list.[N].id
    string    id 主键
  data.list.[N].mindmap_id
    string    脑图id
  data.list.[N].name
    string    名称
  data.list.[N].node_id
    string    节点id
  data.list.[N].status
    string    状态
  data.list.[N].status_type
    string    状态类型
  data.list.[N].tc_counts
    string    tc数量
  data.list.[N].test_cases
    string    测试用例
  data.list.[N].update_time
    string    更新时间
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
"{\n  \"code\": \"success\",\n  \"data\": {\n    \"total\": 1,\n    \"list\": [\n      {\n        \"id\": \"842EAE75E4FA447DA8B3FC8F57814E13\",\n        \"app\": null,\n        \"name\": \"子主题\",\n        \"status\": \"\",\n        \"deleted\": \"no\",\n        \"create_time\": \"2024/06/25 15:21:41 GMT+08:00\",\n        \"creator_name\": \"hehe lwx1开发人员21\",\n        \"creator_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n        \"updator_name\": \"--\",\n        \"updator_num\": null,\n        \"update_name\": \"hehe lwx1开发人员21\",\n        \"update_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n        \"update_time\": \"2024/06/25 15:21:41 GMT+08:00\",\n        \"mindmap_id\": \"e8d050841fb14263b1a92399ba140c63\",\n        \"node_id\": \"D5116205235546DB90FE855E7E3A234A\",\n        \"status_type\": \"auto\",\n        \"tc_counts\": \"{\\\"passCases\\\":0,\\\"failCases\\\":0,\\\"allCases\\\":0}\",\n        \"scene_tree_id\": null,\n        \"pbi_id\": null,\n        \"domain_id\": null,\n        \"test_cases\": \"[]\",\n        \"delete_time\": null,\n        \"project_id\": \"fb07002bf4ae4317a855b590a86a52e0\"\n      }\n    ],\n    \"offset\": 1,\n    \"limit\": 10,\n    \"pages\": 1,\n    \"size\": 1\n  },\n  \"message\": null\n}"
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
        "id": "string",
        "mindmap_id": "string",
        "name": "string",
        "node_id": "string",
        "status": "string",
        "status_type": "string",
        "tc_counts": "string",
        "test_cases": "string",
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
        "app": "string",
        "create_time": "string",
        "creator_name": "string",
        "creator_num": "string",
        "delete_time": "string",
        "deleted": "string",
        "id": "string",
        "mindmap_id": "string",
        "name": "string",
        "node_id": "string",
        "status": "string",
        "status_type": "string",
        "tc_counts": "string",
        "test_cases": "string",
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
        "app": "string",
        "create_time": "string",
        "creator_name": "string",
        "creator_num": "string",
        "delete_time": "string",
        "deleted": "string",
        "id": "string",
        "mindmap_id": "string",
        "name": "string",
        "node_id": "string",
        "status": "string",
        "status_type": "string",
        "tc_counts": "string",
        "test_cases": "string",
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
        "app": "string",
        "create_time": "string",
        "creator_name": "string",
        "creator_num": "string",
        "delete_time": "string",
        "deleted": "string",
        "id": "string",
        "mindmap_id": "string",
        "name": "string",
        "node_id": "string",
        "status": "string",
        "status_type": "string",
        "tc_counts": "string",
        "test_cases": "string",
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
        "app": "string",
        "create_time": "string",
        "creator_name": "string",
        "creator_num": "string",
        "delete_time": "string",
        "deleted": "string",
        "id": "string",
        "mindmap_id": "string",
        "name": "string",
        "node_id": "string",
        "status": "string",
        "status_type": "string",
        "tc_counts": "string",
        "test_cases": "string",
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
