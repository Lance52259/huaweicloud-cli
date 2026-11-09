# ShowTemplateByPage

根据条件分页获取模板V3

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/templates/page`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --params.creator_num
    optional    string    body    创建人ID
  --params.limit
    optional    integer    body    每页显示的条目数量，最大支持200条
  --params.name
    optional    string    body    脑图名称
  --params.offset
    optional    integer    body    起始偏移量，表示从此偏移量开始查询，offset大于等于0，小于等于100000
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ShowTemplateByPage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ShowTemplateByPage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "params": {
      "creator_num": "string",
      "limit": 10,
      "name": "string",
      "offset": 1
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
hcloud Cloudtest ShowTemplateByPage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    -
  data.limit
    integer    每页显示的条目数量，最大支持200条
  data.list.[N].create_time
    string    创建时间
  data.list.[N].creator_name
    string    创建人名称
  data.list.[N].creator_num
    string    创建人工号
  data.list.[N].description
    string    描述
  data.list.[N].id
    string    id 主键
  data.list.[N].is_default
    string    是否默认
  data.list.[N].mindmap
    string    脑图json
  data.list.[N].name
    string    名称
  data.list.[N].update_time
    string    更新时间
  data.list.[N].editPermission
    boolean    编辑权限
  data.list.[N].deletePermission
    boolean    删除权限
  data.offset
    integer    起始偏移量，表示从此偏移量开始查询，offset大于等于0，小于等于100000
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
"{\n  \"code\": \"success\",\n  \"data\": {\n    \"total\": 1,\n    \"list\": [\n      {\n        \"id\": \"c6a480ae11ab46dba378af06a210c87b\",\n        \"app\": null,\n        \"description\": \"\",\n        \"mindmap\": null,\n        \"name\": \"123132\",\n        \"editPermission\": true,\n        \"deletePermission\": true,\n        \"is_default\": null,\n        \"use_times\": null,\n        \"product_name\": null,\n        \"product_id\": null,\n        \"create_time\": \"2024/06/18 14:02:56 GMT+08:00\",\n        \"creator_name\": \"devcloud_testman_lwx613414_01\",\n        \"creator_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n        \"update_time\": \"2024/06/18 14:59:28 GMT+08:00\",\n        \"project_id\": \"fb07002bf4ae4317a855b590a86a52e0\"\n      }\n    ],\n    \"offset\": 1,\n    \"limit\": 9,\n    \"pages\": 1,\n    \"size\": 1\n  },\n  \"message\": null\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "string",
  "data": {
    "limit": 10,
    "list": [
      {
        "create_time": "string",
        "creator_name": "string",
        "creator_num": "string",
        "deletePermission": true,
        "description": "string",
        "editPermission": true,
        "id": "string",
        "is_default": "string",
        "mindmap": "string",
        "name": "string",
        "update_time": "string"
      }
    ],
    "offset": 1,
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
    "limit": 10,
    "list": [
      {
        "create_time": "string",
        "creator_name": "string",
        "creator_num": "string",
        "deletePermission": true,
        "description": "string",
        "editPermission": true,
        "id": "string",
        "is_default": "string",
        "mindmap": "string",
        "name": "string",
        "update_time": "string"
      }
    ],
    "offset": 1,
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
    "limit": 10,
    "list": [
      {
        "create_time": "string",
        "creator_name": "string",
        "creator_num": "string",
        "deletePermission": true,
        "description": "string",
        "editPermission": true,
        "id": "string",
        "is_default": "string",
        "mindmap": "string",
        "name": "string",
        "update_time": "string"
      }
    ],
    "offset": 1,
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
    "limit": 10,
    "list": [
      {
        "create_time": "string",
        "creator_name": "string",
        "creator_num": "string",
        "deletePermission": true,
        "description": "string",
        "editPermission": true,
        "id": "string",
        "is_default": "string",
        "mindmap": "string",
        "name": "string",
        "update_time": "string"
      }
    ],
    "offset": 1,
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
    "limit": 10,
    "list": [
      {
        "create_time": "string",
        "creator_name": "string",
        "creator_num": "string",
        "deletePermission": true,
        "description": "string",
        "editPermission": true,
        "id": "string",
        "is_default": "string",
        "mindmap": "string",
        "name": "string",
        "update_time": "string"
      }
    ],
    "offset": 1,
    "pages": 0,
    "size": 0,
    "total": 0
  },
  "message": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
