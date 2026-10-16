# ShowHealthCompareJobDetail

查询健康对比任务详情。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/health-compare-jobs/{{compare_job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --compare_job_id
    required    string    path    对比任务ID。
  --job_id
    required    string    path    任务ID。
```

## 请求示例

```bash
hcloud DRS ShowHealthCompareJobDetail/v5 --cli-profile=profileName --project_id=value --compare_job_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    对比任务ID。
  type
    string    对比类型：
    object_comparison：对象对比。
    lines：行对比。
    account：用户对比。
  start_time
    string    开始时间，UTC时间，例如：2024-04-03T08:00:01Z。
  end_time
    string    结束时间，UTC时间，例如：2024-04-03T08:00:01Z。
  status
    string    对比任务的状态。取值：
    - RUNNING：运行中。
    - WAITING_FOR_RUNNING：等待启动中。
    - SUCCESSFUL：完成。
    - FAILED：失败。
    - CANCELLED：已取消。
    - TIMEOUT_INTERRUPT：超时中断。
    - FULL_DOING：全量校验中。
    - INCRE_DOING：增量校验中。
  job_name
    string    任务名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "end_time": "2024-04-07T10:00:09Z",
  "id": "3bca29b5-419a-409d-a8d1-d892aa12bf53",
  "job_name": "DRS-7754",
  "start_time": "2024-04-07T10:00:01Z",
  "status": "SUCCESSFUL",
  "type": "lines,object_comparison"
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
