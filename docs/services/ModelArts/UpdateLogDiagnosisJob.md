# UpdateLogDiagnosisJob

更新日志诊断作业接口用于用户更新已有日志诊断作业的信息

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/brain/log-diagnosis-jobs/{{job_id}}`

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
  --description
    optional    string    body    **参数解释**：添加的对作业的描述。
    **约束限制**：不涉及。
    **取值范围**：字符串,长度为0到256之间。
    **默认取值**：
```

## 请求示例

```bash
hcloud ModelArts UpdateLogDiagnosisJob --cli-profile=profileName --project_id=value --job_id=value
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
  "id": "f8ab3ae2-2111-4be9-a5a9-ddf84cadfd3e",
  "job_status": "CREATING",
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
