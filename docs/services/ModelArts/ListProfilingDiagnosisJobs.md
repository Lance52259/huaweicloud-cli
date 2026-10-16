# ListProfilingDiagnosisJobs

查询profiling诊断作业列表接口用于获取指定工作空间下的profiling诊断作业信息，包括作业状态、创建时间等。该接口适用于以下场景：用户需要监控多个profiling诊断作业的状态、查看作业执行情况或管理诊断任务。使用该接口的前提条件是用户已创建至少一个profiling诊断作业且具有管理员权限，同时需提供正确的项目ID和工作空间ID。调用该接口后，用户将获得profiling诊断作业的列表信息，便于进一步分析或处理。若用户无权限访问或指定的工作空间不存在，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/brain/profiling-diagnosis-jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --create_end_time
    optional    string    query    **参数解释**：创建结束时间。
    **约束限制**：可以与QueryCreateStartTime配合使用从而限定一个具体的时间范围。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --create_start_time
    optional    string    query    **参数解释**：创建开始时间。
    **约束限制**：可以与QueryCreateEndTime配合使用从而限定一个具体的时间范围。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --creator
    optional    string    query    **参数解释**：创建者。
    **约束限制**：不涉及。
    **取值范围**：长度为[0,50]的字符串。
    **默认取值**：不涉及。
  --id
    optional    string    query    **参数解释**：作业ID，支持模糊查询。
    **约束限制**：不涉及。
    **取值范围**：只允许输入长度为1到36位由数字、英文、下划线（_）或中划线（-）组成的字符，且开头和结尾不能有空格。
    **默认取值**：不涉及。
  --limit
    optional    integer    query    **参数解释**：指定每一页返回的最大条目数。
    **约束限制**：不涉及。
    **取值范围**：[1,100]。
    **默认取值**：10。
  --name
    optional    string    query    **参数解释**：巡检作业名称，支持模糊查询。
    **约束限制**：不涉及。
    **取值范围**：只允许输入长度为 1 到 64 位由数字、中文、英文、下划线（_）或中划线（-）组成的字符。
    **默认取值**：不涉及。
  --offset
    optional    integer    query    **参数解释**：偏移量，表示从此偏移量开始查询。
    **约束限制**：不涉及。
    **取值范围**：[0,1000000000]。
    **默认取值**：0。
  --result_status
    optional    string    query    **参数解释**：结果。
    **约束限制**：不涉及。
    **取值范围**：
      - ABNORMAL：异常
      - NORMAL：正常
    **默认取值**：不涉及。
  --status
    optional    string    query    **参数解释**：作业状态。
    **约束限制**：不涉及。
    **取值范围**：
      - CREATING：创建中
      - CREATE_FAILED: 创建失败
      - PENDING：排队中
      - RUNNING：运行中
      - FAILED：作业失败
      - SUCCEEDED：作业成功
      - TIMEOUT：作业超时
    **默认取值**：不涉及。
  --update_end_time
    optional    string    query    **参数解释**：更新结束时间。
    **约束限制**：可以与QueryUpdateStartTime配合使用从而限定一个具体的时间范围。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --update_start_time
    optional    string    query    **参数解释**：更新开始时间。
    **约束限制**：可以与QueryUpdateEndTime配合使用从而限定一个具体的时间范围。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --workspace_id
    optional    string    query    **参数解释**：工作空间ID。
    **约束限制**：不涉及。
    **取值范围**：0或长度为32的字符串。
    **默认取值**：0。
```

## 请求示例

1. 执行 `hcloud ModelArts ListProfilingDiagnosisJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListProfilingDiagnosisJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "create_end_time": "value",
    "create_start_time": "value",
    "creator": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "result_status": "value",
    "status": "value",
    "update_end_time": "value",
    "update_start_time": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud ModelArts ListProfilingDiagnosisJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items.[N].create_time
    string    **参数解释**：作业创建时间。
    **取值范围**：不涉及。
  items.[N].creator
    string    **参数解释**：创建者。
    **取值范围**：[0,50]。
  items.[N].description
    string    **参数解释**：添加的对作业的描述。
    **约束限制**：不涉及。
    **取值范围**：字符串,长度为0到256之间。
    **默认取值**：
  items.[N].diagnosis_conclusion
    string    **参数解释**：巡检结果。
    **取值范围**：
      - ABNORMAL：异常
      - NORMAL：正常
  items.[N].diagnosis_time
    integer    **参数解释**：诊断耗时。
    **取值范围**：[0,100000]。
  items.[N].estimated_time
    integer    预估时间（分钟）
  items.[N].id
    string    **参数解释**：作业ID。
    **取值范围**：长度为[1,36]的英文字符、数字和中划线(-)的组合。
  items.[N].job_status
    string    **参数解释**：作业状态。
    **取值范围**：
      - CREATING：创建中
      - CREATE_FAILED: 创建失败
      - PENDING：排队中
      - RUNNING：运行中
      - FAILED：作业失败
      - SUCCEEDED：作业成功
      - TIMEOUT：作业超时
      - TERMINATING：终止中
      - TERMINATED：作业终止
  items.[N].message
    string    **参数解释**：报错信息。
    **取值范围**：[0,500]。
  items.[N].name
    string    **参数解释**：profiling诊断作业名称。
    **取值范围**：只允许输入长度为 1 到 64 位由数字、中文、英文、下划线（_）或中划线（-）组成的字符。
  items.[N].result_status
    string    **参数解释**：巡检结果。
    **取值范围**：
      - ABNORMAL：异常
      - NORMAL：正常
  items.[N].update_time
    string    **参数解释**：作业更新时间。
    **取值范围**：不涉及。
  total
    integer    **参数解释**：profiling诊断作业总数。
    **取值范围**：[0,1000]。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "create_time": "2025-03-25T21:47:00Z",
      "creator": "creator-1",
      "description": "description of job",
      "diagnosis_conclusion": "NORMAL",
      "diagnosis_time": 1000,
      "estimated_time": 10,
      "id": "f8ab3ae2-2111-4be9-a5a9-ddf84cadfd3e",
      "job_status": "CREATING",
      "message": "obs路径不存在",
      "name": "profiling-diagnosis-job1",
      "result_status": "NORMAL",
      "update_time": "2025-03-25T21:47:00Z"
    }
  ],
  "total": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "param error",
  "request_id": "52ddc05511cba830947205b703171ee7",
  "solution_msg": "Please take a rest and obtain it again.If you need more help, provide X-Request-Id=xxx and contact O\u0026M personnel."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "Incorrect token or token resolution failed",
  "request_id": "52ddc05511cba830947205b703171ee7",
  "solution_msg": "Please take a rest and obtain it again.If you need more help, provide X-Request-Id=xxx and contact O\u0026M personnel."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "X-Auth-Token is invalid in the request",
  "request_id": "52ddc05511cba830947205b703171ee7",
  "solution_msg": "Please take a rest and obtain it again.If you need more help, provide X-Request-Id=xxx and contact O\u0026M personnel."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "internal error",
  "request_id": "52ddc05511cba830947205b703171ee7",
  "solution_msg": "Please take a rest and obtain it again.If you need more help, provide X-Request-Id=xxx and contact O\u0026M personnel."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
