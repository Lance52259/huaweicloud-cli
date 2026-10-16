# SetSqlLimitingSwitchNew

设置SQL限流开关

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/sql-limiting/set-sql-limiting-switch`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --engine_type
    required    string    body    数据库引擎类型
  --switch_on
    required    boolean    body    开关状态
```

## 请求示例

```bash
hcloud DAS SetSqlLimitingSwitchNew --cli-profile=profileName --project_id=value --instance_id=value --engine_type=value --switch_on=true
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  switch_on
    string    开关状态
  retry
    boolean    是否需要重试
  error_msg
    string    错误信息
  status
    boolean    状态
  detail_status
    string    详细状态
  fail_reason
    string    失败原因
  job_id
    string    工作流ID
  job_status
    string    工作流状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "detail_status": "string",
  "error_msg": "string",
  "fail_reason": "string",
  "job_id": "string",
  "job_status": "string",
  "retry": true,
  "status": true,
  "switch_on": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
