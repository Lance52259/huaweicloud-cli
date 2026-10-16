# ShowTaskTypeSummary

查询任务统计信息

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/task-type-summary`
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
  --task_status
    optional    string    query    任务状态，取值范围success,failed,running,skipped,timeout
```

## 请求示例

1. 执行 `hcloud BCC ShowTaskTypeSummary --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC ShowTaskTypeSummary --skeleton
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
    "task_status": "value"
  }
}
```

```bash
hcloud BCC ShowTaskTypeSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  filter.region_id
    string    区域ID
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
  summary.backup_task_count
    integer    备份任务总数
  summary.replication_task_count
    integer    复制任务总数
  summary.restore_task_count
    integer    恢复任务总数
  summary.delete_task_count
    integer    删除备份任务总数
  summary.vault_delete_task_count
    integer    删除存储库任务总数
  summary.remove_resource_task_count
    integer    移除存储库资源总数
  count
    integer    打点数据的条数
  datapoints.[N].statistics_date
    string    统计日期
  datapoints.[N].total_task_count
    integer    当前统计周期内的所有类型任务数量
  datapoints.[N].backup_task_count
    integer    当前统计周期内的备份任务数
  datapoints.[N].replication_task_count
    integer    当前统计周期内的复制任务数
  datapoints.[N].restore_task_count
    integer    当前统计周期内的恢复任务数
  datapoints.[N].delete_task_count
    integer    当前统计周期内的删除备份任务数
  datapoints.[N].vault_delete_task_count
    integer    当前统计周期内的删除存储库任务数
  datapoints.[N].remove_resource_task_count
    integer    当前统计周期内的移除存储库资源数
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
