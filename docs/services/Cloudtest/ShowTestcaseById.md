# ShowTestcaseById

根据id获取测试用例对象V2

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/testcases/{{id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    用例ID
```

## 请求示例

```bash
hcloud Cloudtest ShowTestcaseById --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  data.auto_type
    string    自动化类型
  data.case_design_desc
    string    用例设计描述
  data.case_name
    string    用例名称
  data.case_num
    string    用例编号
  data.create_time
    string    创建时间
  data.creator_name
    string    创建人名字
  data.creator_num
    string    创建人工号
  data.deleted
    string    删除状态
  data.expected_results
    string    预期结果
  data.extra_param
    string    额外模板字段：以json形式存储，前台解析
  data.factor_combination_json
    string    因子组合json
  data.operation_and_expected_result
    string    操作及预期结果
  data.id
    string    id 主键
  data.is_archive
    boolean    状态
  data.mindmap_id
    string    脑图id
  data.node_id
    string    节点id
  data.batch_id
    string    批次id
  data.branch_id
    string    分支ID
  data.plan_id
    string    计划ID
  data.prerequisite
    string    用例前置步骤
  data.test_case_level
    string    测试用例级别
  data.test_procedure
    string    测试步骤
  data.update_name
    string    更新人名字
  data.update_num
    string    更新人工号
  data.update_time
    string    更新时间
  data.url
    string    url
  data.uri
    string    uri
  data.project_id
    string    项目id
  data.service_id
    string    服务id
  message
    string    错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"code\": \"success\",\n  \"data\": {\n    \"id\": \"73A365009A6B491ABBCCAFD1847317BB\",\n    \"prerequisite\": \"\",\n    \"url\": null,\n    \"uri\": null,\n    \"deleted\": \"no\",\n    \"create_time\": \"2024/07/15 10:31:46 GMT+08:00\",\n    \"creator_name\": \"devcloud_testman_lwx613414_01\",\n    \"creator_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n    \"updator_name\": null,\n    \"updator_num\": null,\n    \"update_name\": \"devcloud_testman_lwx613414_01\",\n    \"update_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n    \"update_time\": \"2024/07/15 10:31:46 GMT+08:00\",\n    \"case_name\": \"子主题\",\n    \"test_procedure\": \"\",\n    \"expected_results\": \"\",\n    \"operation_and_expected_result\": null,\n    \"case_design_desc\": null,\n    \"case_num\": \"t_001\",\n    \"auto_type\": \"true\",\n    \"test_case_level\": \"2\",\n    \"node_id\": \"C0B4A07814A24789B32C74A059A61841\",\n    \"mindmap_id\": \"e62e535a9d4349b394197e8b9f9bd151\",\n    \"is_archive\": null,\n    \"extra_param\": null,\n    \"project_id\": \"fb07002bf4ae4317a855b590a86a52e0\",\n    \"factor_combination_json\": null,\n    \"batch_id\": null,\n    \"service_id\": null,\n    \"branch_id\": null,\n    \"plan_id\": null\n  },\n  \"message\": null\n}"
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
