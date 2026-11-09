# ShowTestcaseByPage

根据条件分页获取测试用例对象V2

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/testcases/page`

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

执行 `hcloud Cloudtest ShowTestcaseByPage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ShowTestcaseByPage --skeleton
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
hcloud Cloudtest ShowTestcaseByPage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    -
  data.limit
    integer    -
  data.list.[N].auto_type
    string    自动化类型
  data.list.[N].case_design_desc
    string    用例设计描述
  data.list.[N].case_name
    string    用例名称
  data.list.[N].case_num
    string    用例编号
  data.list.[N].create_time
    string    创建时间
  data.list.[N].creator_name
    string    创建人名字
  data.list.[N].creator_num
    string    创建人工号
  data.list.[N].deleted
    string    删除状态
  data.list.[N].expected_results
    string    预期结果
  data.list.[N].extra_param
    string    额外模板字段：以json形式存储，前台解析
  data.list.[N].factor_combination_json
    string    因子组合json
  data.list.[N].operation_and_expected_result
    string    操作及预期结果
  data.list.[N].id
    string    id 主键
  data.list.[N].is_archive
    boolean    状态
  data.list.[N].mindmap_id
    string    脑图id
  data.list.[N].node_id
    string    节点id
  data.list.[N].batch_id
    string    批次id
  data.list.[N].branch_id
    string    分支ID
  data.list.[N].plan_id
    string    计划ID
  data.list.[N].prerequisite
    string    用例前置步骤
  data.list.[N].test_case_level
    string    测试用例级别
  data.list.[N].test_procedure
    string    测试步骤
  data.list.[N].update_name
    string    更新人名字
  data.list.[N].update_num
    string    更新人工号
  data.list.[N].update_time
    string    更新时间
  data.list.[N].url
    string    url
  data.list.[N].uri
    string    uri
  data.list.[N].project_id
    string    项目id
  data.list.[N].service_id
    string    服务id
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
"{\n  \"code\": \"success\",\n  \"data\": {\n    \"total\": 1,\n    \"list\": [\n      {\n        \"id\": \"7153613B788A4EB490B236996491C16A\",\n        \"prerequisite\": \"\",\n        \"url\": null,\n        \"uri\": null,\n        \"deleted\": \"no\",\n        \"create_time\": \"2024/06/25 15:26:57 GMT+08:00\",\n        \"creator_name\": \"hehe lwx1开发人员21\",\n        \"creator_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n        \"updator_name\": \"--\",\n        \"updator_num\": null,\n        \"update_name\": \"hehe lwx1开发人员21\",\n        \"update_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n        \"update_time\": \"2024/06/25 15:26:57 GMT+08:00\",\n        \"case_name\": \"子主题\",\n        \"test_procedure\": \"\",\n        \"expected_results\": \"\",\n        \"operation_and_expected_result\": null,\n        \"case_design_desc\": null,\n        \"case_num\": \"testcase-01\",\n        \"auto_type\": \"true\",\n        \"test_case_level\": \"2\",\n        \"node_id\": \"30F39751A4DF41E783106F4B755CDDF6\",\n        \"mindmap_id\": \"e8d050841fb14263b1a92399ba140c63\",\n        \"is_archive\": null,\n        \"extra_param\": null,\n        \"project_id\": \"fb07002bf4ae4317a855b590a86a52e0\",\n        \"factor_combination_json\": null,\n        \"batch_id\": null,\n        \"service_id\": null,\n        \"branch_id\": null,\n        \"plan_id\": null\n      }\n    ],\n    \"offset\": 1,\n    \"limit\": 10,\n    \"pages\": 1,\n    \"size\": 1\n  },\n  \"message\": null\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "string",
  "data": {
    "limit": 0,
    "list": [
      {
        "auto_type": "string",
        "batch_id": "string",
        "branch_id": "string",
        "case_design_desc": "string",
        "case_name": "string",
        "case_num": "string",
        "create_time": "string",
        "creator_name": "string",
        "creator_num": "string",
        "deleted": "string",
        "expected_results": "string",
        "extra_param": "string",
        "factor_combination_json": "string",
        "id": "string",
        "is_archive": true,
        "mindmap_id": "string",
        "node_id": "string",
        "operation_and_expected_result": "string",
        "plan_id": "string",
        "prerequisite": "string",
        "project_id": "string",
        "service_id": "string",
        "test_case_level": "string",
        "test_procedure": "string",
        "update_name": "string",
        "update_num": "string",
        "update_time": "string",
        "uri": "string",
        "url": "string"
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
        "auto_type": "string",
        "batch_id": "string",
        "branch_id": "string",
        "case_design_desc": "string",
        "case_name": "string",
        "case_num": "string",
        "create_time": "string",
        "creator_name": "string",
        "creator_num": "string",
        "deleted": "string",
        "expected_results": "string",
        "extra_param": "string",
        "factor_combination_json": "string",
        "id": "string",
        "is_archive": true,
        "mindmap_id": "string",
        "node_id": "string",
        "operation_and_expected_result": "string",
        "plan_id": "string",
        "prerequisite": "string",
        "project_id": "string",
        "service_id": "string",
        "test_case_level": "string",
        "test_procedure": "string",
        "update_name": "string",
        "update_num": "string",
        "update_time": "string",
        "uri": "string",
        "url": "string"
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
        "auto_type": "string",
        "batch_id": "string",
        "branch_id": "string",
        "case_design_desc": "string",
        "case_name": "string",
        "case_num": "string",
        "create_time": "string",
        "creator_name": "string",
        "creator_num": "string",
        "deleted": "string",
        "expected_results": "string",
        "extra_param": "string",
        "factor_combination_json": "string",
        "id": "string",
        "is_archive": true,
        "mindmap_id": "string",
        "node_id": "string",
        "operation_and_expected_result": "string",
        "plan_id": "string",
        "prerequisite": "string",
        "project_id": "string",
        "service_id": "string",
        "test_case_level": "string",
        "test_procedure": "string",
        "update_name": "string",
        "update_num": "string",
        "update_time": "string",
        "uri": "string",
        "url": "string"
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
        "auto_type": "string",
        "batch_id": "string",
        "branch_id": "string",
        "case_design_desc": "string",
        "case_name": "string",
        "case_num": "string",
        "create_time": "string",
        "creator_name": "string",
        "creator_num": "string",
        "deleted": "string",
        "expected_results": "string",
        "extra_param": "string",
        "factor_combination_json": "string",
        "id": "string",
        "is_archive": true,
        "mindmap_id": "string",
        "node_id": "string",
        "operation_and_expected_result": "string",
        "plan_id": "string",
        "prerequisite": "string",
        "project_id": "string",
        "service_id": "string",
        "test_case_level": "string",
        "test_procedure": "string",
        "update_name": "string",
        "update_num": "string",
        "update_time": "string",
        "uri": "string",
        "url": "string"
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
        "auto_type": "string",
        "batch_id": "string",
        "branch_id": "string",
        "case_design_desc": "string",
        "case_name": "string",
        "case_num": "string",
        "create_time": "string",
        "creator_name": "string",
        "creator_num": "string",
        "deleted": "string",
        "expected_results": "string",
        "extra_param": "string",
        "factor_combination_json": "string",
        "id": "string",
        "is_archive": true,
        "mindmap_id": "string",
        "node_id": "string",
        "operation_and_expected_result": "string",
        "plan_id": "string",
        "prerequisite": "string",
        "project_id": "string",
        "service_id": "string",
        "test_case_level": "string",
        "test_procedure": "string",
        "update_name": "string",
        "update_num": "string",
        "update_time": "string",
        "uri": "string",
        "url": "string"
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
