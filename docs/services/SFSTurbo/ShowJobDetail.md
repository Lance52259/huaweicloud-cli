# ShowJobDetail

用于查询SFS Turbo异步API的执行状态。例如：可使用调用创建并绑定LDAP配置接口时返回的jobId，通过该接口查询job的执行状态。

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sfs-turbo/jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    job ID
```

## 请求示例

```bash
hcloud SFSTurbo ShowJobDetail --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    job的状态。success：成功。running：运行中。failed：失败。waiting：等待执行。
  job_id
    string    job的ID。
  job_type
    string    job的类型。
  begin_time
    string    job开始时间。UTC时间，格式：'2016-01-02 15:04:05'。
  end_time
    string    job结束时间。UTC时间，格式：'2016-01-02 15:04:05'。
  error_code
    string    job执行失败时的错误码。
  fail_reason
    string    job执行失败时的错误原因。
  sub_jobs.[N].status
    string    子任务的状态。success：成功。running：运行中。failed：失败。waiting：等待执行。
  sub_jobs.[N].job_id
    string    子任务的ID。
  sub_jobs.[N].job_type
    string    子任务的类型。
  sub_jobs.[N].begin_time
    string    子任务开始时间。UTC时间，格式：'2016-01-02 15:04:05'
  sub_jobs.[N].end_time
    string    子任务结束时间。UTC时间，格式：'2016-01-02 15:04:05'
  sub_jobs.[N].error_code
    string    子任务执行失败时的错误码
  sub_jobs.[N].fail_reason
    string    子任务执行失败时的错误原因
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "begin_time": "2023-07-26 09:33:58",
  "end_time": "2023-07-26 09:33:58",
  "job_id": "26f6b565-xxxx-XXXX-xxxx-03f0bd975433",
  "job_type": "bind_ldap",
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "SFS.TURBO.0001",
  "errMsg": "parameter error"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "errCode": "SFS.TURBO.0001",
  "errMsg": "parameter error"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "SFS.TURBO.0005",
  "errMsg": "Internal server error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
