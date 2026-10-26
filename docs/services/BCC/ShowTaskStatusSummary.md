# ShowTaskStatusSummary

查询任务统计信息

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/task-status-summary`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud BCC ShowTaskStatusSummary --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC ShowTaskStatusSummary --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BCC ShowTaskStatusSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
