# ShowMindMapById

根据id获取脑图对象

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/mindmaps/{{id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    脑图ID
```

## 请求示例

```bash
hcloud Cloudtest ShowMindMapById --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    -
  data.create_time
    string    创建时间
  data.creator_name
    string    创建人名称
  data.creator_num
    string    创建人工号
  data.folder_id
    string    文件路径
  data.folder_root_id
    string    根目录id
  data.id
    string    id 主键
  data.max_depth
    integer    脑图最大深度
  data.mindmap
    string    脑图JSON
  data.name
    string    脑图名称
  data.project_id
    string    项目id
  data.update_time
    string    更新时间
  message
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"code\": \"success\",\n  \"data\": {\n    \"id\": \"e8d050841fb14263b1a92399ba140c63\",\n    \"mindmap\": \"{\\\"root\\\": {\\\"id\\\": \\\"e8d050841fb14263b1a92399ba140c63\\\", \\\"text\\\": \\\"思维导图\\\", \\\"shape\\\": \\\"box\\\", \\\"layout\\\": \\\"map\\\", \\\"children\\\": [{\\\"id\\\": \\\"30F39751A4DF41E783106F4B755CDDF6\\\", \\\"side\\\": \\\"right\\\", \\\"text\\\": \\\"子主题\\\", \\\"children\\\": [], \\\"testcase\\\": {\\\"tcInfo\\\": {\\\"id\\\": \\\"7153613B788A4EB490B236996491C16A\\\", \\\"node_id\\\": \\\"30F39751A4DF41E783106F4B755CDDF6\\\", \\\"case_num\\\": \\\"testcase-01\\\", \\\"auto_type\\\": \\\"true\\\", \\\"case_name\\\": \\\"子主题\\\", \\\"mindmap_id\\\": \\\"e8d050841fb14263b1a92399ba140c63\\\", \\\"prerequisite\\\": \\\"\\\", \\\"test_procedure\\\": \\\"\\\", \\\"test_case_level\\\": \\\"2\\\", \\\"expected_results\\\": \\\"\\\"}, \\\"tcStatus\\\": \\\"init\\\", \\\"archiveCaseId\\\": \\\"\\\"}, \\\"testPoint\\\": {\\\"id\\\": \\\"69CA038CEDBA4C39B489529B54DDF0DC\\\"}}]}}\",\n    \"name\": \"思维导图\",\n    \"privacy\": null,\n    \"app\": null,\n    \"create_time\": \"2024/06/20 15:33:06 GMT+08:00\",\n    \"creator_name\": \"devcloud_testman_lwx613414_01\",\n    \"creator_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n    \"updator_name\": null,\n    \"updator_num\": null,\n    \"update_name\": \"devcloud_testman_lwx613414_01\",\n    \"update_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n    \"update_time\": \"2024/06/25 15:26:57 GMT+08:00\",\n    \"folder_id\": \"v91k0000viueqa9j\",\n    \"project_id\": \"fb07002bf4ae4317a855b590a86a52e0\",\n    \"folder_root_id\": \"feature_root_id\",\n    \"branch_uri\": \"v91j0000viceusv6\",\n    \"iterator_uri\": \"\",\n    \"is_master\": 1,\n    \"max_depth\": null,\n    \"map_version\": null\n  },\n  \"message\": null\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "string",
  "data": {
    "create_time": "string",
    "creator_name": "string",
    "creator_num": "string",
    "folder_id": "string",
    "folder_root_id": "string",
    "id": "string",
    "max_depth": 0,
    "mindmap": "string",
    "name": "string",
    "project_id": "string",
    "update_time": "string"
  },
  "message": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "code": "string",
  "data": {
    "create_time": "string",
    "creator_name": "string",
    "creator_num": "string",
    "folder_id": "string",
    "folder_root_id": "string",
    "id": "string",
    "max_depth": 0,
    "mindmap": "string",
    "name": "string",
    "project_id": "string",
    "update_time": "string"
  },
  "message": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "code": "string",
  "data": {
    "create_time": "string",
    "creator_name": "string",
    "creator_num": "string",
    "folder_id": "string",
    "folder_root_id": "string",
    "id": "string",
    "max_depth": 0,
    "mindmap": "string",
    "name": "string",
    "project_id": "string",
    "update_time": "string"
  },
  "message": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "code": "string",
  "data": {
    "create_time": "string",
    "creator_name": "string",
    "creator_num": "string",
    "folder_id": "string",
    "folder_root_id": "string",
    "id": "string",
    "max_depth": 0,
    "mindmap": "string",
    "name": "string",
    "project_id": "string",
    "update_time": "string"
  },
  "message": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
