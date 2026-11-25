# ListAuraDataframeJob

查询Aura Dataframe Job列表。
此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/aura-dataframe-jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --endpoint_id
    optional    string    query    **参数解释**：端点ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128的任意字符组合。
    **默认取值**：不涉及。
  --id
    optional    string    query    **参数解释**：作业ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128的任意字符组合。
    **默认取值**：不涉及。
  --limit
    optional    integer    query    **参数解释**：分页数量。
    **约束限制**：不涉及。
    **取值范围**：长度为1~100。
    **默认取值**：不涉及。
  --offset
    optional    integer    query    **参数解释**：分页偏移。
    **约束限制**：不涉及。
    **取值范围**：长度为0~100。
    **默认取值**：不涉及。
  --status
    optional    string    query    **参数解释**：作业状态。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128的任意字符组合。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake ListAuraDataframeJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ListAuraDataframeJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "endpoint_id": "value",
    "id": "value",
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake ListAuraDataframeJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_list.[N].id
    string    **参数解释**：作业ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128的任意字符组合。
    **默认取值**：不涉及。
  job_list.[N].name
    string    **参数解释**：作业名称。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128的任意字符组合。
    **默认取值**：不涉及。
  job_list.[N].description
    string    **参数解释**：描述信息。
    **约束限制**：不涉及。
    **取值范围**：长度为0-1024的任意字符组合，不包含“!”、“<”、“>”、“=”、“&”、“"”、“'”。
    **默认取值**：不涉及。
  job_list.[N].status
    string    **参数解释**：作业状态。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128的任意字符组合。
    **默认取值**：不涉及。
  job_list.[N].entrypoint
    string    **参数解释**：作业启动命令。
    **约束限制**：不涉及。
    **取值范围**：长度为1~1024的任意字符组合。
    **默认取值**：不涉及。
  job_list.[N].duration
    integer    **参数解释**：运行时长，单位：秒。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  job_list.[N].create_user.domain_name
    string    **参数解释**：账户名称。
    **约束限制**：不涉及。
    **取值范围**：长度为[0,64]个字符。
    **默认取值**：不涉及。
  job_list.[N].create_user.domain_id
    string    **参数解释**：账号ID。
    **约束限制**：不涉及。
    **取值范围**：长度为[1,36]的数字、英文字符和中划线(-)的组合。
    **默认取值**：不涉及。
  job_list.[N].create_user.user_name
    string    **参数解释**：用户名称。
    **约束限制**：不涉及。
    **取值范围**：长度为[0,64]个字符。
    **默认取值**：不涉及。
  job_list.[N].create_user.user_id
    string    **参数解释**：用户ID。
    **约束限制**：不涉及。
    **取值范围**：长度为[1,36]的数字、英文字符和中划线(-)的组合。
    **默认取值**：不涉及。
  job_list.[N].create_time
    string    **参数解释**：资源创建时间，使用UTC时间，ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSXXX，例如：2025-01-10T03:37:12.000+00:00。
    **取值范围**：不涉及。
  job_list.[N].start_time
    string    **参数解释**：作业开始执行的时间。使用UTC时间格式，格式为yyyy-MM-ddTHH:mm:ssZ，例如2023-05-30T12:24:30.401Z。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  job_list.[N].end_time
    string    **参数解释**：结束时间。使用UTC时间格式，格式为yyyy-MM-ddTHH:mm:ssZ，例如2023-05-30T12:24:30.401Z。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  job_list.[N].execution_result.exit_code
    string    **参数解释**：作业执行退出码。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128的任意字符组合。
    **默认取值**：不涉及。
  job_list.[N].execution_result.error_msg
    string    **参数解释**：作业执行错误信息。
    **约束限制**：不涉及。
    **取值范围**：长度为1~1024的任意字符组合。
    **默认取值**：不涉及。
  job_list.[N].error.error_code
    string    **参数解释**：错误码。
    **取值范围**：长度为8~36个字符。
  job_list.[N].error.error_msg
    string    **参数解释**：错误描述。
    **取值范围**：长度为2~512个字符。
  job_list.[N].error.solution_msg
    string    **参数解释**：解决方案。
    **取值范围**：长度为0~4096个字符。
  job_list.[N].sessions.[N].session_id
    string    **参数解释**：Session ID。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  job_list.[N].sessions.[N].status
    string    **参数解释**：Session 状态。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  job_list.[N].sessions.[N].create_time
    string    **参数解释**：资源创建时间，使用UTC时间，ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSXXX，例如：2025-01-10T03:37:12.000+00:00。
    **取值范围**：不涉及。
  job_list.[N].sessions.[N].end_time
    string    **参数解释**：结束时间。使用UTC时间格式，格式为yyyy-MM-ddTHH:mm:ssZ，例如2023-05-30T12:24:30.401Z。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  job_list.[N].sessions.[N].statements.[N].statement_id
    string    **参数解释**：Statement ID。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  job_list.[N].sessions.[N].statements.[N].status
    string    **参数解释**：执行状态。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  job_list.[N].sessions.[N].statements.[N].statement_content
    string    **参数解释**：SQL 执行内容。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  job_list.[N].sessions.[N].statements.[N].tuple_processed
    integer    **参数解释**：已处理条数。
    **约束限制**：由 operator_realtime 上报更新。
    **取值范围**：不涉及。
    **默认取值**：0。
  job_list.[N].sessions.[N].statements.[N].create_time
    string    **参数解释**：资源创建时间，使用UTC时间，ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSXXX，例如：2025-01-10T03:37:12.000+00:00。
    **取值范围**：不涉及。
  job_list.[N].sessions.[N].statements.[N].finish_time
    string    **参数解释**：结束时间。使用UTC时间格式，格式为yyyy-MM-ddTHH:mm:ssZ，例如2023-05-30T12:24:30.401Z。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  total
    integer    **参数解释**：作业总数。
    **约束限制**：不涉及。
    **取值范围**：不涉及
    **默认取值**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "create_time": "2026-07-28T10:00:00Z",
      "create_user": {
        "id": "user-001",
        "name": "analyst"
      },
      "id": "job-12345678",
      "name": "my-dataframe-job",
      "start_time": "2026-07-28T10:01:00Z",
      "status": "RUNNING"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.00092031",
  "error_msg": "Invalid parameter name",
  "solution_msg": "Please enter parameters in the correct format."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.00090030",
  "error_msg": "Unauthorized requests.",
  "solution_msg": "Check permissions and retry after authorization."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AIDataLake.00090009",
  "error_msg": "The resource not exists.",
  "solution_msg": "Please try to use correct info."
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
