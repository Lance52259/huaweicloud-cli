# SearchNew

全量SQL搜索

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/fullsql/search`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_at
    required    integer    query    结束时间（Unix timestamp），单位：毫秒
  --instance_id
    required    string    query    实例ID，实例的唯一标识
  --start_at
    required    integer    query    开始时间（Unix timestamp），单位：毫秒
  --affect_max
    optional    integer    query    最大影响行数
  --affect_min
    optional    integer    query    最小影响行数
  --asc
    optional    boolean    query    排序顺序，true（正序）、false（逆序）
  --client_ip_list
    optional    string    query    客户端IP，可组合，用逗号分隔
  --cost_max
    optional    number    query    最大执行耗时（毫秒）
  --cost_min
    optional    number    query    最小执行耗时（毫秒）
  --db_list
    optional    string    query    数据库，可组合，用逗号分隔
  --fuzzy
    optional    string    query    是否模糊匹配
  --keyword
    optional    string    query    关键字，可组合，用逗号分隔
  --node_id
    optional    string    query    节点ID，实例节点的唯一标识
  --operation_list
    optional    string    query    操作类型，可组合，用逗号分隔
  --page_no
    optional    integer    query    页码
  --page_size
    optional    integer    query    每页记录数
  --return_max
    optional    integer    query    最大返回行数
  --return_min
    optional    integer    query    最小返回行数
  --scan_max
    optional    integer    query    最大扫描行数
  --scan_min
    optional    integer    query    最小扫描行数
  --session_id_list
    optional    string    query    会话ID，可组合，用逗号分隔
  --sort_field
    optional    string    query    排序字段，取值范围：execute_at（执行时间）、execute_cost（执行耗时）、lock_wait_time（锁等待时间）、rows_examined（扫描行数）、rows_returned（返回行数）
  --sql_template_ids
    optional    string    query    SQL模板ID，可组合，用逗号分隔
  --status_list
    optional    string    query    执行状态，可组合，用逗号分隔
  --task_id
    optional    integer    query    SQL洞察任务ID，与task_ids参数二选一
  --task_ids
    optional    array<integer>    query    SQL洞察任务ID列表，时间范围大于1天的SQL洞察任务后台将拆分为多个任务解析，与task_id参数二选一
  --thread_id_list
    optional    string    query    线程ID，可组合，用逗号分隔
  --trx_id_list
    optional    string    query    事务ID，可组合，用逗号分隔
  --user_list
    optional    string    query    用户名，可组合，用逗号分隔
```

## 请求示例

1. 执行 `hcloud DAS SearchNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS SearchNew --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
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
    "instance_id": "value",
    "keyword": "value",
    "node_id": "value",
    "operation_list": "value",
    "page_no": 1,
    "page_size": 1,
    "return_max": 1,
    "return_min": 1,
    "scan_max": 1,
    "scan_min": 1,
    "session_id_list": "value",
    "sort_field": "value",
    "sql_template_ids": "value",
    "start_at": 1,
    "status_list": "value",
    "task_id": 1,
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
hcloud DAS SearchNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sql_item_dto_list.[N].id
    string    SQL的ID值
  sql_item_dto_list.[N].operate_type
    string    操作类型
  sql_item_dto_list.[N].sql_template_id
    string    模板ID
  sql_item_dto_list.[N].instance_id
    string    实例ID
  sql_item_dto_list.[N].sql
    string    SQL文本
  sql_item_dto_list.[N].database
    string    数据库名称
  sql_item_dto_list.[N].thread_id
    integer    线程ID
  sql_item_dto_list.[N].username
    string    用户名称
  sql_item_dto_list.[N].client_ip
    string    客户端IP
  sql_item_dto_list.[N].status
    integer    执行状态
  sql_item_dto_list.[N].execute_cost
    number    执行耗时(ms)
  sql_item_dto_list.[N].execute_at
    number    执行时间点(ms)
  sql_item_dto_list.[N].rows_affected
    integer    更新行数
  sql_item_dto_list.[N].rows_examined
    integer    扫描行数
  sql_item_dto_list.[N].lock_wait_time
    number    锁等待时间
  sql_item_dto_list.[N].rows_returned
    integer    返回行数
  sql_item_dto_list.[N].trx_id
    integer    事务ID
  sql_item_dto_list.[N].cpu_time
    integer    CPU耗时
  sql_item_dto_list.[N].send_bytes
    integer    网络发送字节数
  sql_item_dto_list.[N].query_tables
    string    查询中所有的表名（格式：库名.表名|库名.表名）
  sql_item_dto_list.[N].innodb_io_read_bytes
    integer    物理IO读字节数
  sql_item_dto_list.[N].innodb_io_read
    integer    物理IO读次数
  sql_item_dto_list.[N].innodb_io_read_wait
    number    物理IO读取等待耗时（ms）
  sql_item_dto_list.[N].innodb_lock_wait
    number    行锁等待耗时（ms）
  sql_item_dto_list.[N].innodb_queue_wait
    number    进入innodb的等待耗时（ms）
  sql_item_dto_list.[N].kernel_version
    string    内核版本号
  sql_item_dto_list.[N].query_time_detail
    string    SQL执行各阶段细分耗时
  sql_item_dto_list.[N].session_id
    string    会话ID
  sql_item_dto_list.[N].error_no
    integer    错误码
  sql_item_dto_list.[N].node_id
    string    节点ID，实例节点的唯一标识
  sql_item_dto_list.[N].logical_reads
    integer    sqlserver IO逻辑读
  sql_item_dto_list.[N].physical_reads
    integer    sqlserver IO物理读
  sql_item_dto_list.[N].writes
    integer    sqlserver IO写
  sql_item_dto_list.[N].app_name
    string    sqlserver 应用名
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
