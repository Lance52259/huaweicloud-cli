# ShowDiagnosisNode

查询指定诊断记录下的指定诊断步骤的详情。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/diagnosis/tasks/{{task_id}}/node/{{code}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --code
    required    string    path    诊断步骤编码
  --task_id
    required    string    path    诊断工单ID
  --instance_id
    required    string    query    被诊断实例ID
```

## 请求示例

```bash
hcloud COC ShowDiagnosisNode --cli-profile=profileName --code=value --task_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    error_code
  error_msg
    string    error_msg
  data.id
    string    id
  data.code
    string    code
  data.name
    string    诊断步骤名称
  data.name_zh
    string    诊断步骤名称(中文)
  data.diagnosis_task_id
    string    诊断任务ID
  data.status
    string    任务状态，waiting,executing,failed,finish,cancel
  data.diagnosis_record_id
    string    诊断步骤主键ID
  data.start_time
    string    诊断步骤开始时间
  data.end_time
    string    诊断步骤结束时间
  data.message
    string    诊断步骤执行结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "code": "string",
    "diagnosis_record_id": "string",
    "diagnosis_task_id": "string",
    "end_time": "string",
    "id": "string",
    "message": "string",
    "name": "string",
    "name_zh": "string",
    "start_time": "string",
    "status": "string"
  },
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
