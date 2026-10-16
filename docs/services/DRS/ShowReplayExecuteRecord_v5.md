# ShowReplayExecuteRecord

查询基于目标库执行时间的回放SQL统计

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/replay-execute-record`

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
  --end_time
    required    integer    query    SQL执行记录的结束时间，格式为秒级时间戳。
  --start_time
    required    integer    query    SQL执行记录的起始时间，格式为秒级时间戳。
  --limit
    optional    integer    query    查询返回记录的数量限制，默认为10，最大值为2000。
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录，默认为0。
```

## 请求示例

1. 执行 `hcloud DRS ShowReplayExecuteRecord/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ShowReplayExecuteRecord/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "limit": 1,
    "offset": 1,
    "start_time": 1
  }
}
```

```bash
hcloud DRS ShowReplayExecuteRecord/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    列表中的项目总数，与分页无关。
  sql_records.[N].execute_time
    integer    执行记录的时间，格式为秒级时间戳。
  sql_records.[N].finished_sql
    integer    执行完的SQL数量。
  sql_records.[N].abnormal_sql
    integer    执行的异常SQL数量。
  sql_records.[N].slow_sql
    integer    执行的慢SQL数量。
  sql_records.[N].total_sql
    integer    执行记录的SQL总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sql_records": [
    {
      "abnormal_sql": 0,
      "execute_time": 1700439961,
      "finished_sql": 1,
      "slow_sql": 0,
      "total_sql": 1
    }
  ],
  "total_count": 1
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
