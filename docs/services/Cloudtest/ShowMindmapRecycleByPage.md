# ShowMindmapRecycleByPage

根据条件分页获取回收站脑图对象V3

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/mindmap-recycles/page`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --params.creator_num
    optional    string    body    创建人工号
  --params.limit
    optional    integer    body    每页显示的条目数量，最大支持200条
  --params.offset
    optional    integer    body    起始偏移量，表示从此偏移量开始查询，offset大于等于0，小于等于100000
  --params.project_id
    optional    string    body    项目ID
  --params.text
    optional    string    body    过滤用字段
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ShowMindmapRecycleByPage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ShowMindmapRecycleByPage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "params": {
      "creator_num": "string",
      "limit": 10,
      "offset": 1,
      "project_id": "string",
      "text": "string"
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
hcloud Cloudtest ShowMindmapRecycleByPage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  data.total
    integer    总条数
  data.list.[N].app
    string    app
  data.list.[N].create_time
    string    创建时间
  data.list.[N].creator_name
    string    创建人名称
  data.list.[N].creator_num
    string    创建人工号
  data.list.[N].folder_id
    string    文件路径
  data.list.[N].folder_root_id
    string    根目录id
  data.list.[N].id
    string    id 主键
  data.list.[N].map_version
    string    脑图版本
  data.list.[N].mindmap
    string    脑图JSON
  data.list.[N].name
    string    脑图名称
  data.list.[N].privacy
    string    脑图是否私有
  data.list.[N].project_id
    string    项目id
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
"{\n  \"code\": \"success\",\n  \"data\": {\n    \"total\": 35,\n    \"list\": [\n      {\n        \"id\": \"1bc13eed54674b13a639b65c9e799b29\",\n        \"mindmap\": null,\n        \"app\": null,\n        \"name\": \"思维导图\",\n        \"privacy\": null,\n        \"create_time\": \"2024/05/22 04:39:41 GMT+08:00\",\n        \"creator_name\": \"devcloud_testman_lwx613414_01\",\n        \"creator_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n        \"updator_name\": null,\n        \"updator_num\": null,\n        \"update_name\": null,\n        \"update_num\": null,\n        \"update_time\": \"2024/05/22 07:38:45 GMT+08:00\",\n        \"map_version\": null,\n        \"project_id\": null,\n        \"folder_id\": null,\n        \"folder_root_id\": null\n      }\n    ],\n    \"offset\": 1,\n    \"limit\": 10,\n    \"pages\": 4,\n    \"size\": 1\n  },\n  \"message\": null\n}"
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
