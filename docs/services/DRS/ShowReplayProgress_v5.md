# ShowReplayProgress

查询录制回放任务进度

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/replay-progress`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
```

## 请求示例

```bash
hcloud DRS ShowReplayProgress/v5 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  progress
    integer    回放进度的百分数
  parse_count
    integer    需要解析的总数
  replay_count
    integer    回放的总数
  task_mode
    string    迁移模式
  process_time
    integer    迁移时间
  transfer_status
    string    迁移状态
  max_time
    integer    回放最大时间
  min_time
    integer    回放最小时间
  now_time
    integer    回放当前时间
  min_export_time
    integer    回放报告最小时间
  max_export_time
    integer    回放报告最大时间
  replay_sql_now_list.[N].thread_id
    integer    会话id
  replay_sql_now_list.[N].created_at
    integer    创建时间
  replay_sql_now_list.[N].modified_at
    integer    修改时间
  replay_sql_now_list.[N].shard_id
    integer    分片id
  replay_sql_now_list.[N].schema_name
    string    schema名称
  replay_sql_now_list.[N].sql_statement
    string    sql语句
  replay_sql_now_list.[N].latency
    integer    原始耗时
  replay_sql_now_list.[N].execute_latency
    integer    执行耗时
  replay_sql_now_list.[N].target_type
    string    目标库类型
  replay_sql_now_list.[N].target_name
    string    目标库标识
  replay_sql_now_list.[N].status
    string    回放状态。取值：
    - running：执行中。
    - finish：已完成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "max_export_time": 1763626722000,
  "max_time": 1763499928000,
  "min_export_time": 1763625851000,
  "min_time": 1763447845000,
  "now_time": 1763499928000,
  "parse_count": 55956,
  "process_time": 1763017610325,
  "progress": 0,
  "remaining_time": 0,
  "replay_count": 55956,
  "replay_sql_now_list": [],
  "task_mode": "FULL_INCR_TRANS",
  "transfer_status": "REPLAY_FINISH"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10020000",
  "error_msg": "Incorrect parameter type."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
