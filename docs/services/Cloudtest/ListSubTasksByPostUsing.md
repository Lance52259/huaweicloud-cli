# ListSubTasksByPostUsing

根据条件查询子任务集合

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v1/projects/{{service_id}}/testsuite/results`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_id
    required    string    path    服务id
  --more
    optional    boolean    body    -
  --notSetReleaseDev
    optional    boolean    body    未设置发布版本
  --page_number
    optional    integer    body    页码
  --page_size
    optional    integer    body    每页大小
  --parent_sub_task_id
    optional    string    body    父任务id
  --plan_id
    optional    string    body    测试计划id
  --release_dev.[N]
    optional    array<string>    body    -| 发布的版本，空数组：代表所有未设置的； null或者无此字段，搜索所有版本 有内容：搜索所有版本
  --results.[N]
    optional    array<integer>    body    -
  --start_time_begin
    optional    integer    body    任务执行第一次时间
  --start_time_end
    optional    integer    body    任务执行最后一次时间
  --state
    optional    integer    body    状态
  --states.[N]
    optional    array<integer>    body    子任务状态列表
  --sub_task_id
    optional    string    body    子任务任务id
  --suite_type
    optional    integer    body    测试套类型
  --task_id
    optional    string    body    任务id
  --task_type_id
    optional    string    body    任务类型，1=拨测，2=冒烟
  --test_service_id
    optional    string    body    项目id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ListSubTasksByPostUsing --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ListSubTasksByPostUsing --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "more": true,
    "notSetReleaseDev": true,
    "page_number": 0,
    "page_size": 0,
    "parent_sub_task_id": "string",
    "plan_id": "string",
    "release_dev": [
      {}
    ],
    "results": [
      {}
    ],
    "start_time_begin": 0,
    "start_time_end": 0,
    "state": 0,
    "states": [
      {}
    ],
    "sub_task_id": "string",
    "suite_type": 0,
    "task_id": "string",
    "task_type_id": "string",
    "test_service_id": "string"
  },
  "path": {
    "service_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ListSubTasksByPostUsing --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  list.[N]
    array<object>    返回结果
  page_num
    integer    页码
  page_size
    integer    分页大小
  total_page
    integer    总页数
  total_size
    integer    总条数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"list\": [\n    {\n      \"id\": \"e24c624a465149faab801925e8f8fc47\",\n      \"state\": 1,\n      \"progress\": 100,\n      \"caseSuccess\": 0,\n      \"caseFailed\": 1,\n      \"caseNotExecuted\": 0,\n      \"caseOthers\": 0,\n      \"envInfo\": {\n        \"envId\": \"85bb2c9e2f96402e982006ab5bd82b3c\",\n        \"envName\": \"Default Environment\"\n      },\n      \"test_service_id\": \"85376aff7fa3447e8749bce4c6c7fc76\",\n      \"create_user\": \"jack\",\n      \"create_time\": 1784689051000,\n      \"update_user\": \"jack\",\n      \"update_time\": 1784689378000,\n      \"task_id\": \"v94g00011idgfcf1\",\n      \"start_time\": 1784689051438,\n      \"end_time\": 1784689378076,\n      \"task_type_id\": \"2\",\n      \"case_result_count\": \"{\\\"statistics\\\":{\\\"successrate\\\":0.0},\\\"caseCount\\\":1,\\\"statecount\\\":{\\\"2\\\":0,\\\"4\\\":0,\\\"5\\\":0,\\\"-2\\\":0,\\\"-4\\\":1,\\\"-5\\\":0,\\\"-8\\\":0,\\\"-10\\\":0}}\",\n      \"case_pass_count\": 0,\n      \"case_failed_count\": 1,\n      \"case_error_count\": 0,\n      \"case_timeout_count\": 0,\n      \"case_block_count\": 0,\n      \"case_other_count\": 0,\n      \"case_total\": 1,\n      \"task_name\": \"test_0722_0001\",\n      \"taken_time\": 326638,\n      \"job_name\": \"[\\\"j_8Vv553sL\\\"]\",\n      \"execute_way\": \"1\",\n      \"response_size\": 0,\n      \"release_dev\": \"\",\n      \"plan_id\": \"v91j0000vfrtf0qf\",\n      \"job_names\": [\n        \"j_8Vv553sL\"\n      ]\n    }\n  ],\n  \"page_num\": 1,\n  \"page_size\": 15,\n  \"total_page\": 1,\n  \"total_size\": 1\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
