# ShowLogDiagnosisJob

查询日志诊断作业详情接口用于获取指定日志诊断作业的详细信息，包括作业状态、进度、结果等。该接口适用于以下场景：用户需要监控日志诊断作业的执行情况、查看诊断结果或分析作业状态。使用该接口的前提条件是用户已创建日志诊断作业且具有管理员权限，同时需提供正确的作业ID。调用该接口后，用户将获得日志诊断作业的详细信息，便于进一步分析或处理。若作业ID不存在或用户无权限访问，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/brain/log-diagnosis-jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    **参数解释**：作业ID。
    **约束限制**：不涉及。
    **取值范围**：长度为32的英文字符、数字的组合。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts ShowLogDiagnosisJob --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_time
    string    **参数解释**：作业创建时间。
    **取值范围**：不涉及。
  creator
    string    **参数解释**：创建者。
    **取值范围**：[0,50]。
  description
    string    **参数解释**：添加的对作业的描述。
    **约束限制**：不涉及。
    **取值范围**：字符串,长度为0到256之间。
    **默认取值**：
  diagnosis_conclusion
    string    **参数解释**：巡检结果。
    **取值范围**：
      - ABNORMAL：异常
      - NORMAL：正常
  diagnosis_time
    integer    **参数解释**：诊断耗时。
    **取值范围**：[0,100000]。
  estimated_time
    integer    预估时间（分钟）
  id
    string    **参数解释**：作业ID。
    **取值范围**：长度为[1,36]的英文字符、数字和中划线(-)的组合。
  job_status
    string    **参数解释**：作业状态。
    **取值范围**：
      - CREATING：创建中
      - CREATE_FAILED: 创建失败
      - PENDING：排队中
      - RUNNING：运行中
      - FAILED：作业失败
      - SUCCEEDED：作业成功
      - TIMEOUT：作业超时
      - PARTIAILLY_SUCCEEDED：部分成功
      - TERMINATING：终止中
      - TERMINATED：作业终止
  message
    string    **参数解释**：报错信息。
    **取值范围**：[0,500]。
  name
    string    **参数解释**：日志诊断作业名称。
    **取值范围**：只允许输入长度为 1 到 64 位由数字、中文、英文、下划线（_）或中划线（-）组成的字符。
  obs_info.cann_path
    string    **参数解释**：CANN应用类日志路径。
    **取值范围**：[0,2048]。
  obs_info.device_path
    string    **参数解释**：Device侧日志路径。
    **取值范围**：[0,2048]。
  obs_info.host_path
    string    **参数解释**：Host OS日志路径。
    **取值范围**：[0,2048]。
  obs_info.train_or_infer_path
    string    **参数解释**：训练及推理日志路径。
    **取值范围**：[0,2048]。
  update_time
    string    **参数解释**：作业更新时间。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
  "name": "log diagnosis job 1",
  "obs_info": {
    "cann_path": "obs://bucket/plog/",
    "device_path": "obs://bucket/device/",
    "host_path": "obs://bucket/host/",
    "train_or_infer_path": "obs://bucket/worker-0/"
  },
  "update_time": "2025-03-25T21:47:00Z"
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
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "resource not found",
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
