# ShowMindmapBackupByPage

根据条件分页获取脑图备份对象V3

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/mindmap-backups/page`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --params.bak_name
    optional    string    body    备份名称
  --params.limit
    optional    integer    body    每页显示的条目数量，最大支持200条
  --params.mindmap_id
    optional    string    body    脑图ID
  --params.offset
    optional    integer    body    起始偏移量，表示从此偏移量开始查询，offset大于等于0，小于等于100000
  --params.type
    optional    string    body    备份类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ShowMindmapBackupByPage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ShowMindmapBackupByPage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "params": {
      "bak_name": "string",
      "limit": 10,
      "mindmap_id": "string",
      "offset": 1,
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
hcloud Cloudtest ShowMindmapBackupByPage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  data.total
    integer    总条数
  data.list.[N].bak_name
    string    备份名称
  data.list.[N].create_time
    string    创建时间
  data.list.[N].creator_name
    string    创建人名称
  data.list.[N].creator_num
    string    创建人工号
  data.list.[N].id
    string    id 主键
  data.list.[N].memo
    string    备注
  data.list.[N].mindmap
    string    脑图JSON
  data.list.[N].mindmap_id
    string    脑图Id
  data.list.[N].type
    string    备份类型
  data.list.[N].update_time
    string    更新时间
  data.limit
    integer    每页显示的条目数量，最大支持200条
  data.offset
    integer    起始偏移量，表示从此偏移量开始查询，offset大于等于0，小于等于100000
  data.pages
    integer    总页数
  data.size
    integer    每页条数
  message
    string    错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"code\": \"success\",\n  \"data\": {\n    \"total\": 1,\n    \"list\": [\n      {\n        \"id\": \"4822b31da013415ea25d87854b9351b8\",\n        \"mindmap\": null,\n        \"memo\": \"\",\n        \"type\": null,\n        \"create_time\": \"2024/07/25 10:05:57 GMT+08:00\",\n        \"creator_name\": \"hehe lwx1开发人员21\",\n        \"creator_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n        \"updator_name\": \"--\",\n        \"updator_num\": null,\n        \"update_name\": \"--\",\n        \"update_num\": null,\n        \"update_time\": \"2024/07/25 10:05:57 GMT+08:00\",\n        \"bak_name\": \"111_1721873157503ee723ee3a34f4d37bf612633d67f56b5\",\n        \"mindmap_id\": \"e62e535a9d4349b394197e8b9f9bd151\",\n        \"project_id\": \"fb07002bf4ae4317a855b590a86a52e0\"\n      }\n    ],\n    \"offset\": 1,\n    \"limit\": 10,\n    \"pages\": 1,\n    \"size\": 1\n  },\n  \"message\": null\n}"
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
