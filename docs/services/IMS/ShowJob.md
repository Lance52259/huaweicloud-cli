# ShowJob

该接口为扩展接口，主要用于查询异步接口执行情况，比如查询导出镜像任务的执行状态。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    异步任务ID
```

## 请求示例

```bash
hcloud IMS ShowJob --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    任务状态，目前取值如下：
    SUCCESS：表示该任务执行已经结束，任务执行成功。
    FAIL：表示该任务执行已经结束，任务执行失败。
    RUNNING：表示该任务正在执行。
    INIT：表给任务还未执行，正在初始化。
  job_id
    string    任务ID。
  job_type
    string    任务类型。
  begin_time
    string    任务开始执行时间。格式为UTC时间。
  end_time
    string    任务结束时间。格式为UTC时间。
  error_code
    string    错误码。
  fail_reason
    string    失败原因。
  entities.image_id
    string    镜像ID
  entities.current_task
    string    当前任务名称
  entities.image_name
    string    镜像名称
  entities.addition_error_code
    string    添加错误码
  entities.addition_error_msg
    string    添加错误消息
  entities.error_code
    string    错误码
  entities.error
    string    错误消息
  entities.alarm_code
    string    告警代码
  entities.process_percent
    number    任务执行进度
  entities.results.[N].image_id
    string    镜像ID。
  entities.results.[N].project_id
    string    项目ID。
  entities.results.[N].status
    string    任务状态。
  entities.sub_jobs_result.[N].status
    string    任务状态，目前取值如下：
    SUCCESS：表示该任务执行已经结束，任务执行成功。
    FAIL：表示该任务执行已经结束，任务执行失败。
    RUNNING：表示该任务正在执行。
    INIT：表给任务还未执行，正在初始化。
  entities.sub_jobs_result.[N].job_id
    string    子任务ID。
  entities.sub_jobs_result.[N].job_type
    string    子任务类型。
  entities.sub_jobs_result.[N].begin_time
    string    子任务开始执行时间。格式为UTC时间。
  entities.sub_jobs_result.[N].end_time
    string    子任务结束时间。格式为UTC时间。
  entities.sub_jobs_result.[N].error_code
    string    错误码。
  entities.sub_jobs_result.[N].fail_reason
    string    失败原因。
  entities.sub_jobs_result.[N].entities.image_id
    string    镜像ID。
  entities.sub_jobs_result.[N].entities.image_name
    string    镜像名称
  entities.sub_jobs_list.[N]
    array<string>    子任务ID列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
