# ShowTaskStatusSummary

查询任务统计信息

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/task-status-summary`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID
  --end_time
    optional    string    query    查询范围的结束时间，例如：2025-03-21T09:31:45Z。
  --region_id
    optional    string    query    Region ID
  --resource_type
    optional    string    query    资源类型，取值范围：Server,Volume,Sfs-Turbo,Workspace,MySQL,PostgreSQL,SQLServer,MariaDB,GaussDB
  --start_time
    optional    string    query    查询范围的起始时间，例如：2025-03-20T09:31:45Z。
  --task_type
    optional    string    query    任务类型，取值范围：backup,replication,restore,delete,vault_delete,remove_resource
```

## 请求示例

1. 执行 `hcloud BCC ShowTaskStatusSummary --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC ShowTaskStatusSummary --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "end_time": "value",
    "region_id": "value",
    "resource_type": "value",
    "start_time": "value",
    "task_type": "value"
  }
}
```

```bash
hcloud BCC ShowTaskStatusSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  filter.region_id
    string    区域ID
  filter.task_type
    string    任务类型枚举
  filter.resource_type
    string    Server：云服务器
    Volume：云硬盘
    Sfs-Turbo：高性能文件系统
    Workspace：云桌面
    MySQL：云数据库RDS(MySQL)
    PostgreSQL：云数据库RDS(PostgreSQL)
    SQLServer：云数据库RDS(SQLServer)
    MariaDB：云数据库RDS(MariaDB)
    GaussDB：云数据库GaussDB
  filter.start_time
    string    起始时间
  filter.end_time
    string    结束时间
  summary.total_task_count
    integer    总任务数据
  summary.completed_task_count
    integer    已完成的总任务数
  summary.failed_task_count
    integer    失败的总任务数
  summary.running_task_count
    integer    运行中的总任务数
  summary.skipped_task_count
    integer    跳过的总任务数
  summary.timeout_task_count
    integer    超时的总任务数
  count
    integer    打点数据的条数
  datapoints.[N].statistics_date
    string    统计日期
  datapoints.[N].total_task_count
    integer    当前统计周期内的总任务数
  datapoints.[N].completed_task_count
    integer    当前统计周期内的已完成的任务数
  datapoints.[N].failed_task_count
    integer    当前统计周期内的失败任务数
  datapoints.[N].running_task_count
    integer    当前统计周期内的运行中任务数
  datapoints.[N].skipped_task_count
    integer    当前统计周期内的跳过任务数
  datapoints.[N].timeout_task_count
    integer    当前统计周期内的超时任务数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "datapoints": [
    "string"
  ],
  "filter": "string",
  "summary": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
