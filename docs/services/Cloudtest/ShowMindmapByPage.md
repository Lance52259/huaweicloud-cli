# ShowMindmapByPage

根据条件分页获取脑图对象V3

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/mindmaps/page`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --params.branch_uri
    optional    string    body    分支uri
  --params.creator_num_collection.[N]
    optional    array<string>    body    创建者ID集合
  --params.folder_id_collection.[N]
    optional    array<string>    body    目录ID集合
  --params.folder_root_id
    optional    string    body    根目录ID
  --params.id_collection.[N]
    optional    array<string>    body    主键ID集合
  --params.is_master
    optional    integer    body    是否基线
  --params.iterator_uri
    optional    string    body    计划uri
  --params.limit
    optional    integer    body    每页显示的条目数量，最大支持200条
  --params.name
    optional    string    body    脑图名称
  --params.offset
    optional    integer    body    起始偏移量，表示从此偏移量开始查询，offset大于等于0，小于等于100000
  --params.project_id
    optional    string    body    项目ID
  --params.updater_num_collection.[N]
    optional    array<string>    body    更新人ID集合
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ShowMindmapByPage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ShowMindmapByPage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "params": {
      "branch_uri": "string",
      "creator_num_collection": [
        {}
      ],
      "folder_id_collection": [
        {}
      ],
      "folder_root_id": "string",
      "id_collection": [
        {}
      ],
      "is_master": 0,
      "iterator_uri": "string",
      "limit": 10,
      "name": "string",
      "offset": 1,
      "project_id": "string",
      "updater_num_collection": [
        {}
      ]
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
hcloud Cloudtest ShowMindmapByPage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  params.folder_id_collection.[N]
    array<string>    目录ID集合
  params.creator_num_collection.[N]
    array<string>    创建者ID集合
  params.updater_num_collection.[N]
    array<string>    更新人ID集合
  params.folder_root_id
    string    根目录ID
  params.id_collection.[N]
    array<string>    主键ID集合
  params.offset
    integer    起始偏移量，表示从此偏移量开始查询，offset大于等于0，小于等于100000
  params.limit
    integer    每页显示的条目数量，最大支持200条
  params.name
    string    脑图名称
  params.project_id
    string    项目ID
  params.branch_uri
    string    分支uri
  params.is_master
    integer    是否基线
  params.iterator_uri
    string    计划uri
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"code\": \"success\",\n  \"data\": {\n    \"total\": 1,\n      \"list\": [\n        {\n          \"id\": \"e0fd499609614f12b2fca889ada32162\",\n          \"mindmap\": null,\n          \"name\": \"思维导图\",\n          \"privacy\": null,\n          \"app\": null,\n          \"create_time\": \"2024/05/22 07:38:58 GMT+08:00\",\n          \"creator_name\": \"lwx1开发人员21\",\n          \"creator_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n          \"updator_name\": \"--\",\n          \"updator_num\": null,\n          \"update_name\": \"lwx1开发人员21\",\n          \"update_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n          \"update_time\": \"2024/05/22 07:39:39 GMT+08:00\",\n          \"folder_id\": \"feature_root_id\",\n          \"project_id\": \"fb07002bf4ae4317a855b590a86a52e0\",\n          \"folder_root_id\": \"feature_root_id\",\n          \"branch_uri\": \"v91j0000viceusv6\",\n          \"iterator_uri\": \"\",\n          \"is_master\": 1,\n          \"max_depth\": null,\n          \"map_version\": null\n        }\n      ],\n      \"offset\": 1,\n      \"limit\": 10,\n      \"pages\": 1,\n      \"size\": 1\n  },\n  \"message\": null\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "params": {
    "branch_uri": "string",
    "creator_num_collection": [
      "string"
    ],
    "folder_id_collection": [
      "string"
    ],
    "folder_root_id": "string",
    "id_collection": [
      "string"
    ],
    "is_master": 0,
    "iterator_uri": "string",
    "limit": 10,
    "name": "string",
    "offset": 1,
    "project_id": "string",
    "updater_num_collection": [
      "string"
    ]
  }
}
```
### 错误响应示例（HTTP 401）

```json
{
  "params": {
    "branch_uri": "string",
    "creator_num_collection": [
      "string"
    ],
    "folder_id_collection": [
      "string"
    ],
    "folder_root_id": "string",
    "id_collection": [
      "string"
    ],
    "is_master": 0,
    "iterator_uri": "string",
    "limit": 10,
    "name": "string",
    "offset": 1,
    "project_id": "string",
    "updater_num_collection": [
      "string"
    ]
  }
}
```
### 错误响应示例（HTTP 403）

```json
{
  "params": {
    "branch_uri": "string",
    "creator_num_collection": [
      "string"
    ],
    "folder_id_collection": [
      "string"
    ],
    "folder_root_id": "string",
    "id_collection": [
      "string"
    ],
    "is_master": 0,
    "iterator_uri": "string",
    "limit": 10,
    "name": "string",
    "offset": 1,
    "project_id": "string",
    "updater_num_collection": [
      "string"
    ]
  }
}
```
### 错误响应示例（HTTP 404）

```json
{
  "params": {
    "branch_uri": "string",
    "creator_num_collection": [
      "string"
    ],
    "folder_id_collection": [
      "string"
    ],
    "folder_root_id": "string",
    "id_collection": [
      "string"
    ],
    "is_master": 0,
    "iterator_uri": "string",
    "limit": 10,
    "name": "string",
    "offset": 1,
    "project_id": "string",
    "updater_num_collection": [
      "string"
    ]
  }
}
```
### 错误响应示例（HTTP 500）

```json
{
  "params": {
    "branch_uri": "string",
    "creator_num_collection": [
      "string"
    ],
    "folder_id_collection": [
      "string"
    ],
    "folder_root_id": "string",
    "id_collection": [
      "string"
    ],
    "is_master": 0,
    "iterator_uri": "string",
    "limit": 10,
    "name": "string",
    "offset": 1,
    "project_id": "string",
    "updater_num_collection": [
      "string"
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
