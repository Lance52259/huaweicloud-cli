# ShowDeadLockAnalysisResult

查询死锁日志分析结果

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/dead-lock-analysis`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --dead_lock_id
    required    string    query    死锁唯一标识
  --job_id
    optional    string    query    死锁分析任务唯一标识
  --limit
    optional    integer    query    单次返回数量
  --offset
    optional    integer    query    偏移量
  --transaction_id
    optional    string    query    事务ID
```

## 请求示例

1. 执行 `hcloud DAS ShowDeadLockAnalysisResult --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ShowDeadLockAnalysisResult --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "dead_lock_id": "value",
    "job_id": "value",
    "limit": 1,
    "offset": 1,
    "transaction_id": "value"
  }
}
```

```bash
hcloud DAS ShowDeadLockAnalysisResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dead_lock_id
    string    死锁唯一标识
  job_id
    string    分析任务ID
  status
    string    分析任务状态
  sql_insight_job_id
    integer    SQL洞察任务ID
  transaction_id
    string    查询的事务ID
  total
    integer    该事务下SQL记录总数
  sql_list.[N].sql
    string    SQL语句
  sql_list.[N].occurrence_time
    integer    发生时间
  sql_list.[N].query_time
    integer    执行耗时毫秒
  sql_list.[N].transaction_id
    string    事务ID
  sql_list.[N].sql_template_id
    string    模板ID
  sql_list.[N].node_id
    string    节点ID
  sql_list.[N].db_user
    string    用户名
  sql_list.[N].database
    string    数据库
  sql_list.[N].client
    string    客户端IP
  sql_list.[N].sql_type
    string    SQL类型
  sql_list.[N].status
    integer    执行状态
  sql_list.[N].error_no
    integer    错误码
  sql_list.[N].rows_affected
    integer    更新行数
  sql_list.[N].rows_sent
    integer    返回行数
  sql_list.[N].lock_time
    integer    锁等待时间毫秒
  sql_list.[N].rows_examined
    integer    扫描行数
  sql_list.[N].session_id
    string    线程ID
  sql_list.[N].cpu_time
    integer    CPU耗时(us)
  sql_list.[N].send_bytes
    integer    网络发送字节数
  sql_list.[N].query_tables
    string    查询中所有的表名
  sql_list.[N].innodb_io_read_bytes
    integer    物理I/O读字节数
  sql_list.[N].innodb_io_read
    integer    物理I/O读次数
  sql_list.[N].innodb_io_read_wait
    integer    物理I/O读取等待耗时(ms)
  sql_list.[N].innodb_lock_wait
    integer    物理I/O读取等待耗时(ms)
  sql_list.[N].innodb_queue_wait
    integer    行锁等待耗时(ms)
  transaction_ids.[N]
    array<string>    从死锁事件解析的事务ID列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dead_lock_id": "58e779185a2547509bd0f314a0dbb860in07_4a6f23f4be254776a4f7d3bc22ee9b7dno07_1781230862000",
  "job_id": "d4e9dc05-92d9-493a-9dbf-7aadd30c0457",
  "sql_insight_job_id": 1789,
  "sql_list": [
    "string"
  ],
  "status": "completed",
  "total": 5,
  "transaction_id": "136241",
  "transaction_ids": [
    "136241",
    "136242",
    "136238",
    "136239",
    "136240"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
