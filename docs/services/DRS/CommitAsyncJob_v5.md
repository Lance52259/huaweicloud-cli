# CommitAsyncJob

提交批量创建异步任务，当批量异步任务创建或更新参数后，系统会自动开始进行参数校验，待所有任务成功完成参数校验后并且无报错时，可调用此接口开始创建DRS任务实例。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/batch-async-jobs/{{async_job_id}}/commit`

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
    required    string    path    批量异步创建的任务ID，由创建批量异步任务接口返回。
```

## 请求示例

```bash
hcloud DRS CommitAsyncJob/v5 --cli-profile=profileName --project_id=value --async_job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job.async_job_id
    string    批量异步任务ID。
  job.status
    string    批量异步任务状态。
  job.msg
    string    提交指定ID批量异步任务结果信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job": {
    "async_job_id": "bd4193aa-072d-4ce6-beec-adffc7252341"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
