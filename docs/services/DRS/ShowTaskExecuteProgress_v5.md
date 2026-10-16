# ShowTaskExecuteProgress

查询异步任务执行进度。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{async_job_id}}/progress`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --async_job_id
    required    string    path    异步任务的唯一标识符。调用导出创建模板接口后从响应中获取该ID，用于后续查询任务执行进度。
  --type
    optional    string    query    查询异步任务类型
```

## 请求示例

```bash
hcloud DRS ShowTaskExecuteProgress/v5 --cli-profile=profileName --project_id=value --async_job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    任务状态。
  progress
    string    任务执行进度。
  error_code
    string    错误码。
  error_message
    string    错误信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": "pending"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
