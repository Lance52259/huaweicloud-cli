# ListNetworkDiagnosisJobs

查询网络诊断作业列表接口用于获取所有网络诊断作业的详细信息，包括作业ID、状态、创建时间等。该接口适用于以下场景：用户需要监控网络诊断作业的运行状态、管理多个诊断任务或查看历史诊断记录。使用该接口的前提条件是用户已具备查询权限，并提供有效的项目ID。调用该接口后，用户将获得网络诊断作业的列表信息，便于进一步管理和分析。若项目ID无效或用户无权限访问，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/brain/network-diagnosis-jobs`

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
    optional    string    query    **参数解释**：作业名称，支持模糊查询。
    **约束限制**：不涉及。
    **取值范围**：只允许输入长度为 1 到 64 位由数字、中文、英文、下划线（_）或中划线（-）组成的字符。
    **默认取值**：不涉及。
  --offset
    optional    integer    query    **参数解释**：偏移量，表示从此偏移量开始查询。
    **约束限制**：不涉及。
    **取值范围**：[0,1000000000]。
    **默认取值**：0。
  --status
    optional    string    query    **参数解释**：网络诊断作业状态。
    **约束限制**：不涉及。
    **取值范围**：
      - CREATING：创建中
      - RUNNING：诊断中
      - FAILED：作业失败
      - SUCCEEDED：作业成功
      - TIMEOUT：作业超时
    **默认取值**：不涉及。
  --workspace_id
    optional    string    query    **参数解释**：工作空间ID。
    **约束限制**：不涉及。
    **取值范围**：0或长度为32的字符串。
    **默认取值**：0。
```

## 请求示例

1. 执行 `hcloud ModelArts ListNetworkDiagnosisJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListNetworkDiagnosisJobs --skeleton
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
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "status": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud ModelArts ListNetworkDiagnosisJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  network_jobs.[N].create_time
    string    **参数解释**：作业创建时间。
    **取值范围**：不涉及。
  network_jobs.[N].creator
    string    **参数解释**：作业创建者名称。
    **取值范围**：不涉及。
  network_jobs.[N].estimated_time
    integer    预估时间（分钟）
  network_jobs.[N].id
    string    **参数解释**：网络诊断作业ID。
    **取值范围**：不涉及。
  network_jobs.[N].name
    string    **参数解释**：作业名称。
    **取值范围**：只允许输入长度为 1 到 64 位由数字、中文、英文、下划线（_）或中划线（-）组成的字符。
  network_jobs.[N].result
    string    **参数解释**：网络诊断作业结果。
    **取值范围**：
      - NORMAL：正常
      - ERROR：异常
  network_jobs.[N].status
    string    **参数解释**：网络诊断作业状态。
    **取值范围**：
      - CREATING：创建中
      - RUNNING：诊断中
      - FAILED：作业失败
      - SUCCEEDED：作业成功
      - TIMEOUT：作业超时
  network_jobs.[N].status_message
    string    **参数解释**：作业状态信息，如运行失败的失败信息
    **取值范围**：不涉及。
  network_jobs.[N].type
    string    **参数解释**：网络大脑作业诊断类型。
    **取值范围**：
      - PARAMETER_PLANES：参数面诊断
  total
    integer    **参数解释**：网络作业总数。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "network_jobs": [
    {
      "create_time": "2025-03-25T21:47:00Z",
      "creator": "creator-1",
      "estimated_time": 10,
      "id": "f8ab3ae2-2111-4be9-a5a9-ddf84cadfd3e",
      "name": "InspectionJob-1",
      "result": "NORMAL",
      "status": "CREATING",
      "status_message": "作业执行成功",
      "type": "PARAMETER_PLANE"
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
