# ShowFullSql

查询单条SQL详情。对于分布式版实例，可查询对应SQL的完整执行记录，包含CN和DN上SQL语句执行历史。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/full-sqls/{{sql_exec_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --sql_exec_id
    required    string    path    **参数解释**:
    唯一SQL ID，对应内核字段：debug_query_id。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --id
    optional    integer    query    **参数解释**:
    采集到的全量SQL记录的唯一键ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --sql_id
    optional    string    query    **参数解释**:
    归一化SQL ID，对应内核字段：unique_sql_id。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ShowFullSql --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ShowFullSql --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "sql_exec_id": "value"
  },
  "query": {
    "id": 1,
    "sql_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ShowFullSql --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  trace_statistics.hit_rate
    number    **参数解释**:
    命中率。
    **取值范围**:
    不涉及。
  trace_statistics.db_time
    integer    **参数解释**:
    有效DB时间花费。
    **取值范围**:
    不涉及。
  trace_statistics.cpu_time
    integer    **参数解释**:
    CPU时间（单位：微秒）。
    **取值范围**:
    不涉及。
  trace_statistics.io_time
    integer    **参数解释**:
    IO时间（单位：微秒）。
    **取值范围**:
    不涉及。
  trace_statistics.execution_time
    integer    **参数解释**:
    执行器内执行时间（单位：微秒）。
    **取值范围**:
    不涉及。
  trace_statistics.scan_rows
    integer    **参数解释**:
    扫描行数。
    **取值范围**:
    不涉及。
  trace_statistics.update_rows
    integer    **参数解释**:
    更新行数。
    **取值范围**:
    不涉及。
  trace_statistics.insert_rows
    integer    **参数解释**:
    插入行数。
    **取值范围**:
    不涉及。
  trace_statistics.delete_rows
    integer    **参数解释**:
    删除行数。
    **取值范围**:
    不涉及。
  components.[N].component_id
    string    **参数解释**:
    组件ID。
    **取值范围**:
    不涉及。
  components.[N].db_name
    string    **参数解释**:
    数据库名称。
    **取值范围**:
    不涉及。
  components.[N].schema_name
    string    **参数解释**:
    schema名称。
    **取值范围**:
    不涉及。
  components.[N].origin_node
    string    **参数解释**:
    原始节点。
    **取值范围**:
    不涉及。
  components.[N].username
    string    **参数解释**:
    用户名。
    **取值范围**:
    不涉及。
  components.[N].application_name
    string    **参数解释**:
    用户发起的请求的应用程序名称。
    **取值范围**:
    不涉及。
  components.[N].client_addr
    string    **参数解释**:
    用户发起的请求的客户端地址。
    **取值范围**:
    不涉及。
  components.[N].client_port
    string    **参数解释**:
    用户发起请求的客户端端口。
    **取值范围**:
    不涉及。
  components.[N].parent_sql_id
    string    **参数解释**:
    当前语句的外层SQL的归一化SQL ID。
    **取值范围**:
    不涉及。
  components.[N].sql_id
    string    **参数解释**:
    归一化SQL ID，对应内核字段：unique_sql_id。
    **取值范围**:
    不涉及。
  components.[N].sql_exec_id
    string    **参数解释**:
    唯一SQL ID，对应内核字段：debug_query_id。
    **取值范围**:
    不涉及。
  components.[N].transaction_id
    string    **参数解释**:
    事务ID，对应内核字段：debug_query_id。
    **取值范围**:
    不涉及。
  components.[N].trace_id
    string    **参数解释**:
    链路ID。
    **取值范围**:
    不涉及。
  components.[N].query
    string    **参数解释**:
    归一化SQL。
    **取值范围**:
    不涉及。
  components.[N].sql
    string    **参数解释**:
    解析后的原始SQL文本。
    开启track_stmt_parameter参数后，会把SQL文本中的变量替换成真实值，展示原始的SQL。对于track_stmt_parameter参数关闭时采集的SQL文本，无法获取到SQL参数变量的值，展示的内容为空。
    **取值范围**:
    不涉及。
  components.[N].thread_id
    string    **参数解释**:
    线程ID。
    **取值范围**:
    不涉及。
  components.[N].session_id
    string    **参数解释**:
    会话ID。
    **取值范围**:
    不涉及。
  components.[N].start_time
    string    **参数解释**:
    开始时间，格式为“yyyy-mm-ddThh:mm:ss.SSSSSZ”。
    **取值范围**:
    不涉及。
  components.[N].finish_time
    string    **参数解释**:
    结束时间，格式为“yyyy-mm-ddThh:mm:ss.SSSSSZ”。
    **取值范围**:
    不涉及。
  components.[N].slow_query_threshold
    integer    **参数解释**:
    慢SQL阈值。
    **取值范围**:
    不涉及。
  components.[N].n_soft_parse
    integer    **参数解释**:
    软解析次数。
    **取值范围**:
    不涉及。
  components.[N].n_hard_parse
    integer    **参数解释**:
    硬解析次数。
    **取值范围**:
    不涉及。
  components.[N].query_plan
    string    **参数解释**:
    执行计划。
    **取值范围**:
    不涉及。
  components.[N].n_returned_rows
    integer    **参数解释**:
    SELECT语句的返回结果集行数。
    **取值范围**:
    不涉及。
  components.[N].n_tuples_fetched
    integer    **参数解释**:
    随机扫描行。
    **取值范围**:
    不涉及。
  components.[N].n_tuples_returned
    integer    **参数解释**:
    顺序扫描行。
    **取值范围**:
    不涉及。
  components.[N].n_tuples_inserted
    integer    **参数解释**:
    插入行。
    **取值范围**:
    不涉及。
  components.[N].n_tuples_updated
    integer    **参数解释**:
    更新行。
    **取值范围**:
    不涉及。
  components.[N].n_tuples_deleted
    integer    **参数解释**:
    删除行。
    **取值范围**:
    不涉及。
  components.[N].n_blocks_fetched
    integer    **参数解释**:
    buffer的块访问次数。
    **取值范围**:
    不涉及。""
  components.[N].n_blocks_hit
    integer    **参数解释**:
    buffer的块命中次数。
    **取值范围**:
    不涉及。
  components.[N].db_time
    integer    **参数解释**:
    有效DB时间花费。
    **取值范围**:
    不涉及。
  components.[N].cpu_time
    integer    **参数解释**:
    CPU时间（单位：微秒）。
    **取值范围**:
    不涉及。
  components.[N].execution_time
    integer    **参数解释**:
    执行器内执行时间（单位：微秒）。
    **取值范围**:
    不涉及。
  components.[N].parse_time
    integer    **参数解释**:
    SQL解析时间（单位：微秒）。
    **取值范围**:
    不涉及。
  components.[N].plan_time
    integer    **参数解释**:
    执行器内执行时间（单位：微秒）。
    **取值范围**:
    不涉及。
  components.[N].rewrite_time
    integer    **参数解释**:
    SQL重写时间（单位：微秒）。
    **取值范围**:
    不涉及。
  components.[N].pl_execution_time
    integer    **参数解释**:
    plpgsql上的执行时间（单位：微秒）。
    **取值范围**:
    不涉及。
  components.[N].pl_compilation_time
    integer    **参数解释**:
    plpgsql上的编译时间（单位：微秒）。
    **取值范围**:
    不涉及。
  components.[N].data_io_time
    integer    **参数解释**:
    IO时间（单位：微秒）。
    **取值范围**:
    不涉及。
  components.[N].lock_count
    integer    **参数解释**:
    加锁次数。
    **取值范围**:
    不涉及。
  components.[N].lock_time
    integer    **参数解释**:
    加锁耗时。
    **取值范围**:
    不涉及。
  components.[N].lock_wait_count
    integer    **参数解释**:
    加锁等待次数。
    **取值范围**:
    不涉及。
  components.[N].lock_wait_time
    integer    **参数解释**:
    加锁等待时间。
    **取值范围**:
    不涉及。
  components.[N].details
    string    **参数解释**:
    详细列表。
    **取值范围**:
    不涉及。
  components.[N].is_slow_sql
    boolean    **参数解释**:
    是否慢SQL。
    **取值范围**:
    不涉及。
  components.[N].advise
    string    **参数解释**:
    可能导致该SQL为慢SQL的风险信息。
    **取值范围**:
    不涉及。
  components.[N].finish_status
    string    **参数解释**:
    语句完成状态。
    **取值范围**:
    不涉及。
  components.[N].net_send_info
    string    **参数解释**:
    通过物理连接发送消息的网络状态。
    **取值范围**:
    不涉及。
  components.[N].net_recv_info
    string    **参数解释**:
    通过物理连接接收消息的网络状态。
    **取值范围**:
    不涉及。
  components.[N].net_stream_send_info
    string    **参数解释**:
    通过逻辑连接发送消息的网络状态。
    **取值范围**:
    不涉及。
  components.[N].net_stream_recv_info
    string    **参数解释**:
    通过逻辑连接接收消息的网络状态。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "components": [
    {
      "advise": "",
      "application_name": "cm_agent",
      "client_addr": "127.0.0.1",
      "client_port": "57386",
      "component_id": "cn_5001",
      "cpu_time": 399,
      "data_io_time": 0,
      "db_name": "postgres",
      "db_time": 462,
      "details": "{\"totalLen\":137,\"version\":2,\"events\":[{\"type\":\"IO\",\"name\":\"BufHashTableSearch\",\"duration\":5},{\"type\":\"STATE\",\"name\":\"flush data\",\"duration\":23},{\"type\":\"STATE\",\"name\":\"wait xact start command\",\"duration\":26},{\"type\":\"STATE\",\"name\":\"wait xact commit command\",\"duration\":29}]}",
      "execution_time": 0,
      "finish_status": "normal",
      "finish_time": "2025-09-10 02:01:44 +0000",
      "is_slow_sql": true,
      "lock_count": 3,
      "lock_time": 0,
      "lock_wait_count": 0,
      "lock_wait_time": 0,
      "n_blocks_fetched": 0,
      "n_blocks_hit": 0,
      "n_hard_parse": 0,
      "n_returned_rows": 0,
      "n_soft_parse": 0,
      "n_tuples_deleted": 0,
      "n_tuples_fetched": 0,
      "n_tuples_inserted": 0,
      "n_tuples_returned": 0,
      "n_tuples_updated": 0,
      "net_recv_info": "{\"time\":47, \"n_calls\":2, \"size\":53}",
      "net_send_info": "{\"time\":30, \"n_calls\":2, \"size\":84}",
      "net_stream_recv_info": "{\"time\":0, \"n_calls\":0, \"size\":0}",
      "net_stream_send_info": "{\"time\":0, \"n_calls\":0, \"size\":0}",
      "origin_node": "1120683504",
      "parent_sql_id": "0",
      "parse_time": 9,
      "pl_compilation_time": 0,
      "pl_execution_time": 0,
      "plan_time": 0,
      "query": "SET query_dop = 1;",
      "query_plan": "",
      "rewrite_time": 0,
      "schema_name": "\"$user\",public",
      "session_id": "139890949678656",
      "slow_query_threshold": "0",
      "sql": "",
      "sql_exec_id": "72620543998347760",
      "sql_id": "2892486021",
      "start_time": "2025-09-10 02:01:44 +0000",
      "thread_id": "139890949678656",
      "trace_id": "",
      "transaction_id": "0",
      "username": "rdsAdmin"
    }
  ],
  "trace_statistics": {
    "cpu_time": 399,
    "db_time": 462,
    "delete_rows": 0,
    "execution_time": 0,
    "hit_rate": 0,
    "insert_rows": 0,
    "io_time": 0,
    "scan_rows": 0,
    "total_time": null,
    "update_rows": 0
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
