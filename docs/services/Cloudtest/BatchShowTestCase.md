# BatchShowTestCase

批量查询用例V3

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/testcases`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --params.case_name
    optional    string    body    -
  --params.deleted
    optional    string    body    -
  --params.has_sub_mindmap
    optional    boolean    body    -
  --params.id_collection.[N]
    optional    array<string>    body    -
  --params.is_archive
    optional    boolean    body    -
  --params.limit
    optional    integer    body    -
  --params.mindmap_id
    optional    string    body    -
  --params.node_id
    optional    string    body    -
  --params.node_id_collection.[N]
    optional    array<string>    body    -
  --params.offset
    optional    integer    body    -
  --params.project_id
    optional    string    body    -
  --params.sub_mindmap_id.[N]
    optional    array<string>    body    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest BatchShowTestCase --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest BatchShowTestCase --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "params": {
      "case_name": "string",
      "deleted": "string",
      "has_sub_mindmap": true,
      "id_collection": [
        {}
      ],
      "is_archive": true,
      "limit": 0,
      "mindmap_id": "string",
      "node_id": "string",
      "node_id_collection": [
        {}
      ],
      "offset": 0,
      "project_id": "string",
      "sub_mindmap_id": [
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
hcloud Cloudtest BatchShowTestCase --cli-profile=profileName --cli-jsonInput=request.json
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
"{\n  \"code\": \"success\",\n  \"data\": [\n    {\n      \"id\": \"85b63d1b6e3f4e59be90a8902fbb1dc1\",\n      \"prerequisite\": \"\",\n      \"url\": null,\n      \"uri\": null,\n      \"deleted\": \"no\",\n      \"create_time\": \"2024/07/26 14:14:44 GMT+08:00\",\n      \"creator_name\": \"hehe lwx1开发人员21\",\n      \"creator_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n      \"updator_name\": \"--\",\n      \"updator_num\": null,\n      \"update_name\": \"--\",\n      \"update_num\": null,\n      \"update_time\": null,\n      \"case_name\": \"\u003cscript\u003ealter(1)\u003c/script\u003e_${password}_${username}_1\",\n      \"test_procedure\": null,\n      \"expected_results\": null,\n      \"operation_and_expected_result\": \"[{\\\"operation\\\":\\\"\\\",\\\"expected_result\\\":\\\"\\\"}]\",\n      \"case_design_desc\": \"\",\n      \"case_num\": \"\",\n      \"auto_type\": \"true\",\n      \"test_case_level\": \"2\",\n      \"node_id\": \"6EB4F1C38E3447AD92D6451CE50CB93B\",\n      \"mindmap_id\": \"09d7cde4c26f4e81bf1173b90a0ff142\",\n      \"is_archive\": false,\n      \"extra_param\": \"{\\\"tcStatus\\\":\\\"init\\\"}\",\n      \"project_id\": \"fb07002bf4ae4317a855b590a86a52e0\",\n      \"factor_combination_json\": \"{\\\"combineAlgorithm\\\":\\\"BC\\\",\\\"子主题\\\":{\\\"factor_ids\\\":[\\\"36274DDFF52E4994A888C1CFD81F0BAB\\\"],\\\"value\\\":\\\"222\\\"},\\\"$checked\\\":true,\\\"combineName\\\":\\\"222\\\",\\\"$halfChecked\\\":false}\",\n      \"batch_id\": \"20240726142253_90C7F8B3\",\n      \"service_id\": null,\n      \"branch_id\": null,\n      \"plan_id\": null\n    },\n    {\n      \"id\": \"8bc958fc59f04a4c970edb799c6f6eec\",\n      \"prerequisite\": \"\",\n      \"url\": null,\n      \"uri\": null,\n      \"deleted\": \"no\",\n      \"create_time\": \"2024/07/26 14:14:44 GMT+08:00\",\n      \"creator_name\": \"hehe lwx1开发人员21\",\n      \"creator_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n      \"updator_name\": \"--\",\n      \"updator_num\": null,\n      \"update_name\": \"--\",\n      \"update_num\": null,\n      \"update_time\": null,\n      \"case_name\": \"\u003cscript\u003ealter(1)\u003c/script\u003e_${password}_${username}_0\",\n      \"test_procedure\": null,\n      \"expected_results\": null,\n      \"operation_and_expected_result\": \"[{\\\"operation\\\":\\\"\\\",\\\"expected_result\\\":\\\"\\\"}]\",\n      \"case_design_desc\": \"\",\n      \"case_num\": \"\",\n      \"auto_type\": \"true\",\n      \"test_case_level\": \"2\",\n      \"node_id\": \"6EB4F1C38E3447AD92D6451CE50CB93B\",\n      \"mindmap_id\": \"09d7cde4c26f4e81bf1173b90a0ff142\",\n      \"is_archive\": false,\n      \"extra_param\": \"{\\\"tcStatus\\\":\\\"init\\\"}\",\n      \"project_id\": \"fb07002bf4ae4317a855b590a86a52e0\",\n      \"factor_combination_json\": \"{\\\"combineAlgorithm\\\":\\\"BC\\\",\\\"子主题\\\":{\\\"factor_ids\\\":[\\\"36274DDFF52E4994A888C1CFD81F0BAB\\\"],\\\"value\\\":\\\"111\\\"},\\\"$checked\\\":true,\\\"combineName\\\":\\\"111\\\",\\\"$halfChecked\\\":false}\",\n      \"batch_id\": \"20240726142253_90C7F8B3\",\n      \"service_id\": null,\n      \"branch_id\": null,\n      \"plan_id\": null\n    }\n  ],\n  \"message\": null\n}"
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
