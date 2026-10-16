# ExportFullSqlDetails

全量SQL开关打开后，创建SQL洞察任务，支持按节点、用户名、数据库、操作类型等导出全量SQL明细数据。该功能仅支持付费实例。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/full-sql-search`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --instance_id
    required    string    path    实例ID。
  --end_at
    required    integer    query    结束时间（Unix timestamp），单位：毫秒。
  --start_at
    required    integer    query    开始时间（Unix timestamp），单位：毫秒。
  --affect_max
    optional    integer    query    最大影响行数。
  --affect_min
    optional    integer    query    最小影响行数。
  --asc
    optional    boolean    query    排序顺序（true:正序, false:逆序）。
  --client_ip_list
    optional    string    query    客户端IP（可组合，用空格分隔）。
  --cost_max
    optional    number    query    最大执行耗时（毫秒）。
  --cost_min
    optional    number    query    最小执行耗时（毫秒）。
  --db_list
    optional    string    query    数据库（可组合，用空格分隔）。
  --fuzzy
    optional    string    query    是否模糊匹配。
  --keyword
    optional    string    query    关键字（可组合，用逗号分隔）。
  --limit
    optional    integer    query    每页记录数。最大为100。
  --node_id
    optional    string    query    节点ID。
  --operation_list
    optional    string    query    操作类型（可组合，用空格分隔）。
  --page
    optional    integer    query    页码。
  --return_max
    optional    integer    query    最大返回行数。
  --return_min
    optional    integer    query    最小返回行数。
  --scan_max
    optional    integer    query    最大扫描行数。
  --scan_min
    optional    integer    query    最小扫描行数。
  --session_id_list
    optional    string    query    会话ID（可组合，用空格分隔）。
  --sort_field
    optional    string    query    排序字段（execute_at:执行时间, execute_cost:执行耗时, lock_wait_time:锁等待时间, rows_examined:扫描行数, rows_returned:返回行数）。
  --sql_template_ids
    optional    string    query    SQL模板ID（可组合，用空格分隔）。
  --status_list
    optional    string    query    执行状态（0:成功，1:失败，可组合，用空格分隔）。
  --task_ids
    optional    array<integer>    query    SQL洞察任务ID列表，时间范围大于1天的SQL洞察任务后台将拆分为多个任务解析，该场景支持多任务过滤导出。
  --thread_id_list
    optional    string    query    线程ID（可组合，用空格分隔）。
  --trx_id_list
    optional    string    query    事务ID（可组合，用空格分隔）。
  --user_list
    optional    string    query    用户名（可组合，用空格分隔）。
```

## 请求示例

1. 执行 `hcloud DAS ExportFullSqlDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ExportFullSqlDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "affect_max": 1,
    "affect_min": 1,
    "asc": true,
    "client_ip_list": "value",
    "cost_max": 1,
    "cost_min": 1,
    "db_list": "value",
    "end_at": 1,
    "fuzzy": "value",
    "keyword": "value",
    "limit": 1,
    "node_id": "value",
    "operation_list": "value",
    "page": 1,
    "return_max": 1,
    "return_min": 1,
    "scan_max": 1,
    "scan_min": 1,
    "session_id_list": "value",
    "sort_field": "value",
    "sql_template_ids": "value",
    "start_at": 1,
    "status_list": "value",
    "task_ids": [
      "value1"
    ],
    "thread_id_list": "value",
    "trx_id_list": "value",
    "user_list": "value"
  }
}
```

```bash
hcloud DAS ExportFullSqlDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  full_sql_details.[N].sql
    string    SQL语句。
  full_sql_details.[N].sql_template_id
    string    SQL模板ID。
  full_sql_details.[N].operate_type
    string    操作类型。
  full_sql_details.[N].status
    string    状态。
  full_sql_details.[N].error_no
    string    错误码。
  full_sql_details.[N].database
    string    数据库。
  full_sql_details.[N].thread_id
    string    线程ID。
  full_sql_details.[N].client
    string    客户端。
  full_sql_details.[N].user
    string    用户。
  full_sql_details.[N].execute_at
    integer    执行开始时间（Unix timestamp），单位：毫秒。
  full_sql_details.[N].query_time
    number    执行耗时（毫秒）。
  full_sql_details.[N].lock_time
    number    锁等待耗时（毫秒）。
  full_sql_details.[N].rows_examined
    integer    扫描行数。
  full_sql_details.[N].rows_sent
    integer    返回行数。
  full_sql_details.[N].rows_affected
    integer    更新行数。
  full_sql_details.[N].trx_id
    integer    事务ID。
  full_sql_details.[N].cpu_time
    number    CPU耗时（微秒）。
  full_sql_details.[N].send_bytes
    integer    网络发送字节数。
  full_sql_details.[N].query_tables
    string    查询中所有的表名（格式：库名.表名|库名.表名）。
  full_sql_details.[N].innodb_io_read_bytes
    integer    物理I/O读字节数。
  full_sql_details.[N].innodb_io_read
    integer    物理I/O读次数。
  full_sql_details.[N].innodb_io_read_wait
    number    物理I/O读取等待耗时（毫秒）。
  full_sql_details.[N].innodb_lock_wait
    number    行锁等待耗时（毫秒）。
  full_sql_details.[N].innodb_queue_wait
    number    进入innodb的等待耗时（毫秒）。
  full_sql_details.[N].kernel_version
    string    内核版本号，DDM实例使用。
  full_sql_details.[N].query_time_detail
    string    SQL执行各阶段细分耗时，DDM实例使用。
  full_sql_details.[N].session_id
    string    会话ID。
  full_sql_details.[N].node_id
    string    节点ID。
  total
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "full_sql_details": [
    {
      "client": "100.79.3.154",
      "cpu_time": 0,
      "database": "test_db",
      "error_no": "",
      "execute_at": 1738808280958,
      "lock_time": 0,
      "node_id": "fec05693c76c4f389561051db430324cno01",
      "operate_type": "select",
      "query_time": 90000,
      "rows_affected": 0,
      "rows_examined": 0,
      "rows_sent": 1,
      "sql": "select sleep(90)",
      "sql_template_id": "AAD913807ECE9C66",
      "status": "success",
      "thread_id": "5866666",
      "trx_id": 0,
      "user": "root"
    }
  ],
  "total": 1036
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
