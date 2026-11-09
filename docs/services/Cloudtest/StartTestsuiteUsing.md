# StartTestsuiteUsing

启动测试套

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v1/projects/{{service_id}}/testsuite/{{suite_id}}/start`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_id
    required    string    path    服务id
  --suite_id
    required    string    path    任务id
  --action_id
    optional    integer    body    启停、调试动作（1为启动，0为停止，2为调试）
  --environment_group_id
    optional    string    body    环境Id
  --plan_id
    optional    string    body    测试计划Id
  --taskIds.[N]
    optional    array<string>    body    任务id列表信息
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest StartTestsuiteUsing --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest StartTestsuiteUsing --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action_id": 1,
    "environment_group_id": "string",
    "plan_id": "string",
    "taskIds": [
      {}
    ]
  },
  "path": {
    "service_id": "value",
    "suite_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest StartTestsuiteUsing --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error.code
    string    -
  error.details.[N]
    array<object>    -
  error.reason
    string    -
  error.url
    string    -
  et_trace_id
    string    -
  result.error_reason
    string    任务状态
  result.id
    string    任务ID
  result.name
    string    任务名称
  result.task_state
    integer    任务类型
  result.test_suite_type
    integer    测试套类型
  status
    string    -
  warn.warn_code
    string    -
  warn.warn_msg
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"status\": \"ok\",\n    \"result\": {\n        \"id\": \"v92u00011l81um8t\",\n        \"name\": \"78946513213\",\n        \"task_state\": 4,\n        \"test_suite_type\": 1,\n        \"sub_task_id\": \"5416c9e6534a419e924cf79fb13cfc06\",\n        \"start_time\": 1787727558534,\n        \"plan_id\": \"v92u000110pii5k4\",\n        \"branch_uri\": \"v92u000110pii5k4\"\n    }\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
