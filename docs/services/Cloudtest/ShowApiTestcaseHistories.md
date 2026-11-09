# ShowApiTestcaseHistories

获取用例历史执行数据

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/api-testcases/{{testcase_id}}/execute-histories`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --testcase_id
    required    string    path    测试用例id
  --limit
    optional    integer    query    每页显示的条目数量,最大支持200条
  --offset
    optional    integer    query    起始偏移量，表示从此偏移量开始查询， offset大于等于1
  --plan_id
    optional    string    query    测试计划id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ShowApiTestcaseHistories --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ShowApiTestcaseHistories --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value",
    "testcase_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "plan_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ShowApiTestcaseHistories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    测试用例总数
  project_id
    string    测试服务id
  testcase_id
    string    测试用例id
  testcase_name
    string    测试用例名称
  testcase_results.[N].execute_result_id
    string    结果
  testcase_results.[N].execute_status
    string    测试用例状态
  testcase_results.[N].failure_cause
    string    失败原因
  testcase_results.[N].task_id
    string    任务id
  testcase_results.[N].plan_id
    string    测试计划id
  testcase_results.[N].start_time
    string    开始时间
  testcase_results.[N].end_time
    string    结束时间
  testcase_results.[N].executor_id
    string    执行测试用例用户id
  testcase_results.[N].executor_name
    string    执行测试用例用户name
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"testcase_results\": [\n    {\n      \"execute_result_id\": \"6\",\n      \"execute_status\": \"Complete\",\n      \"failure_cause\": \"用例阻塞\",\n      \"task_id\": \"ff4893796ee1a8aa009ff3a470de55d8\",\n      \"plan_id\": \"ff4893796ee1a8aa009ff3a470de5asd\",\n      \"start_time\": \"2023-07-11 10:50:35 528\",\n      \"executor_id\": \"10c0ad654afd48bb9bdc23b459\",\n      \"executor_name\": \"mike\",\n      \"end_time\": \"2023-07-11 10:50:35 528\"\n    }\n  ],\n  \"project_id\": \"10c0ad654afd48bb9bdc23b4594b1a34\",\n  \"testcase_id\": \"v9050000uoeliufsa\",\n  \"testcase_name\": \"测试用例名称\",\n  \"total_count\": 10\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CLOUDTEST.43401242",
  "error_msg": "返回的错误信息"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CLOUDTEST.43401242",
  "error_msg": "返回的错误信息"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CLOUDTEST.43401242",
  "error_msg": "返回的错误信息"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CLOUDTEST.43401242",
  "error_msg": "返回的错误信息"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CLOUDTEST.43401242",
  "error_msg": "返回的错误信息"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
