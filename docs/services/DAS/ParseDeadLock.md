# ParseDeadLock

一键分析死锁日志

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/dead-lock-analysis`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --dead_lock_id
    required    string    body    死锁唯一标识
```

## 请求示例

```bash
hcloud DAS ParseDeadLock --cli-profile=profileName --project_id=value --instance_id=value --dead_lock_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    一键分析死锁日志任务唯一标识符
  status
    string    任务状态
  sql_insight_job_id
    integer    SQL洞察任务唯一标识符
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "d4e9dc05-92d9-493a-9dbf-7aadd30c0457",
  "sql_insight_job_id": 1789,
  "status": "pending"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
