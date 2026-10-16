# ListEnhanceFullSqlStatistics

查询GaussDB数据库实例全量SQL聚合统计列表，主要统计各唯一SQL ID下的SQL记录总数量以及相关时间指标的平均值。支持增强型条件过滤， 如可以对SQL文本（query字段）进行多条件合并查询，对total_sql_time、sql_count字段进行大于、小于、区间范围等条件的过滤。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/list-full-sql-statistics`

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
  --begin_time
    required    string    body    **参数解释**:
    查询开始时间。
    **约束限制**:
    ISO 8601 UTC格式。模式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量。时区中的+号需要进行URL编码，编码为%2B，时区中的-号无需编码。例如：北京时间偏移显示为+0800，begin_time=2024-03-15T17:20:33+0800，传参时编码为begin_time=2024-03-15T17:20:33%2B0800。
    **取值范围**:
    时间区间（begin_time ~ end_time）不能超过30天。
    **默认取值**:
    不涉及。
  --end_time
    required    string    body    **参数解释**:
    查询结束时间。
    **约束限制**:
    ISO 8601 UTC格式。模式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量。时区中的+号需要进行URL编码，编码为%2B，时区中的-号无需编码。例如：北京时间偏移显示为+0800，end_time=2024-03-16T17:20:33+0800，传参时编码为end_time=2024-03-16T17:20:33%2B0800。
    **取值范围**:
    时间区间（begin_time ~ end_time）不能超过30天。
    **默认取值**:
    不涉及。
  --application_name
    optional    string    body    **参数解释**:
    应用名称。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --client_addr
    optional    string    body    **参数解释**:
    客户端地址。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --client_port
    optional    string    body    **参数解释**:
    客户端端口。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --compare_conditions.[N].enable_equal
    optional    boolean    body    **参数解释**:
    是否使能包含等于，如果为true，则表示包含边界条件（min或max）的取值。
    **约束限制**:
    不涉及。
    **取值范围**:
    - true
    - false
    
    **默认取值**:
    不涉及。
  --compare_conditions.[N].max
    optional    integer    body    **参数解释**:
    最大值判断条件对应取值（小于条件）。
    **约束限制**:
    不涉及。
    **取值范围**:
    [0, 2^63-1]
    **默认取值**:
    不涉及。
  --compare_conditions.[N].min
    optional    integer    body    **参数解释**:
    最小值判断条件对应取值（大于条件）。
    **约束限制**:
    不涉及。
    **取值范围**:
    [0, 2^63-1]
    **默认取值**:
    不涉及。
  --compare_conditions.[N].name
    optional    string    body    **参数解释**:
    查询字段名称，当前仅支持特定的数值字段。
    **约束限制**:
    不涉及。
    **取值范围**:
    - total_sql_time: 总SQL耗时。
    - sql_time：SQL执行次数。
    
    **默认取值**:
    不涉及。
  --compare_conditions.[N].value
    optional    integer    body    **参数解释**:
    等值判断条件对应取值（等于条件）。value的优先级最高，如果value不为空，则忽略min和max的取值设置；value为空时，才使能min和max的条件过滤。
    **约束限制**:
    不涉及。
    **取值范围**:
    [0, 2^63-1]
    **默认取值**:
    不涉及。
  --component_id
    optional    string    body    **参数解释**:
    组件ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --db_name
    optional    string    body    **参数解释**:
    数据库名称。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --is_slow_sql
    optional    boolean    body    **参数解释**:
    是否是慢SQL。
    **约束限制**:
    不涉及。
    **取值范围**:
    - true：是慢SQL。
    - false：不是慢SQL。
    
    **默认取值**:
    不涉及。
  --limit
    optional    integer    body    **参数解释**:
    查询记录数。例如该参数设定为10，则查询结果最多只显示10条记录。
    **约束限制**:
    不涉及。
    **取值范围**:
    [1, 1000]
    **默认取值**:
    默认为10。
  --multi_queries.[N].condition
    optional    string    body    **参数解释**:
    组合条件类型。
    **约束限制**:
    不涉及。
    **取值范围**:
    仅限字符串："AND"、"OR"。
    **默认取值**:
    不涉及。
  --multi_queries.[N].is_fuzzy
    optional    boolean    body    **参数解释**:
    多个过滤检索条件内容集合。
    **约束限制**:
    只支持为true进行模糊查询。
    **取值范围**:
    - true：模糊查询。
    - false：精确匹配。
    
    **默认取值**:
    true
  --multi_queries.[N].name
    optional    string    body    **参数解释**：
    查询字段名称。
    **约束限制**：
    只支持字符串"query"。
    **取值范围**：
    由英文字母（大小写）、数字或下划线组成，长度为 1 至 128 个字符。
    **默认取值**：
    不涉及。
  --multi_queries.[N].values.[N]
    optional    array<string>    body    **参数解释**:
    多个过滤检索条件内容集合。由 1 至 5 个字符串组成的列表。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --node_id
    optional    string    body    **参数解释**:
    节点ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --offset
    optional    integer    body    **参数解释**:
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。例如：该参数指定为0，limit指定为10，则只展示第1~10条数据。
    **约束限制**:
    不涉及。
    **取值范围**:
    [0, 9223372036854774807]
    **默认取值**:
    默认为0（偏移0条数据，表示从第一条数据开始查询）。
  --order
    optional    string    body    **参数解释**:
    排序方式，支持升序和降序。
    **约束限制**:
    不涉及。
    **取值范围**:
    - DESC：降序。
    - ASC：升序。
    
    **默认取值**:
    DESC
  --order_by
    optional    string    body    **参数解释**:
    排序字段。
    **约束限制**:
    不涉及。
    **取值范围**:
    - sql_id
    - sql_count
    - avg_db_time
    - avg_cpu_time
    - avg_execution_time
    - avg_data_io_time
    - start_time_stamp
    
    **默认取值**:
    sql_count
  --query
    optional    string    body    **参数解释**:
    SQL文本。
    **约束限制**:
    不涉及。
    **取值范围**:
    长度1~4096。
    **默认取值**:
    不涉及。
  --schema_name
    optional    string    body    **参数解释**:
    schema名称。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --sql_exec_id
    optional    string    body    **参数解释**:
    唯一SQL ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --sql_id
    optional    string    body    **参数解释**:
    归一化SQL ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --trace_id
    optional    string    body    **参数解释**:
    链路ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --transaction_id
    optional    string    body    **参数解释**:
    事务ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --username
    optional    string    body    **参数解释**:
    用户名称。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListEnhanceFullSqlStatistics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListEnhanceFullSqlStatistics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "application_name": "value",
    "begin_time": "value",
    "client_addr": "value",
    "client_port": "value",
    "compare_conditions": [
      {
        "enable_equal": true,
        "max": 1,
        "min": 1,
        "name": "value",
        "value": 1
      }
    ],
    "component_id": "value",
    "db_name": "value",
    "end_time": "value",
    "is_slow_sql": true,
    "limit": 1,
    "multi_queries": [
      {
        "condition": "value",
        "is_fuzzy": true,
        "name": "value",
        "values": [
          {}
        ]
      }
    ],
    "node_id": "value",
    "offset": 1,
    "order": "value",
    "order_by": "value",
    "query": "value",
    "schema_name": "value",
    "sql_exec_id": "value",
    "sql_id": "value",
    "trace_id": "value",
    "transaction_id": "value",
    "username": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ListEnhanceFullSqlStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释**:
    全量SQL聚合统计列表总数。
    **取值范围**:
    不涉及。
  statistics.[N].template
    string    **参数解释**:
    SQL模板。未开启实例内核GUC参数（track_stmt_parameter）时，展示的是归一化SQL模板内容；开启该参数后，展示的是随机一条SQL记录中截断参数列表后的内容。
    **取值范围**:
    不涉及。
  statistics.[N].sql_id
    string    **参数解释**:
    归一化SQL ID。
    **取值范围**:
    不涉及。
  statistics.[N].sql_count
    integer    **参数解释**:
    汇总SQL条目数。
    **取值范围**:
    不涉及。
  statistics.[N].total_sql_time
    integer    **参数解释**:
    总SQL耗时（微秒）。
    **取值范围**:
    不涉及。
  statistics.[N].avg_sql_time
    integer    **参数解释**:
    平均SQL耗时（微秒）。
    **取值范围**:
    不涉及。
  statistics.[N].total_db_time
    integer    **参数解释**:
    总有效DB耗时（微秒）。
    **取值范围**:
    不涉及。
  statistics.[N].total_cpu_time
    integer    **参数解释**:
    总CPU耗时（微秒）。
    **取值范围**:
    不涉及。
  statistics.[N].avg_parse_time
    integer    **参数解释**:
    平均解释器时间（微秒）。
    **取值范围**:
    不涉及。
  statistics.[N].avg_plan_time
    integer    **参数解释**:
    平均执行计划时间（微秒）。
    **取值范围**:
    不涉及。
  statistics.[N].total_data_io_time
    integer    **参数解释**:
    总IO耗时（微秒）。
    **取值范围**:
    不涉及。
  statistics.[N].avg_n_returned_rows
    integer    **参数解释**:
    平均返回行数。
    **取值范围**:
    不涉及。
  statistics.[N].avg_n_tuples_fetched
    integer    **参数解释**:
    平均扫描行数。
    **取值范围**:
    不涉及。
  statistics.[N].avg_db_time
    integer    **参数解释**:
    平均有效DB耗时（微秒）。
    **取值范围**:
    不涉及。
  statistics.[N].avg_cpu_time
    integer    **参数解释**:
    平均CPU执行耗时（微秒）。
    **取值范围**:
    不涉及。
  statistics.[N].avg_data_io_time
    integer    **参数解释**:
    平均IO耗时（微秒）。
    **取值范围**:
    不涉及。
  statistics.[N].avg_execution_time
    integer    **参数解释**:
    平均SQL执行器内执行时间（微秒）。
    **取值范围**:
    不涉及。
  statistics.[N].avg_n_blocks_hit
    integer    **参数解释**:
    平均Buffer块命中次数。
    **取值范围**:
    不涉及。
  statistics.[N].start_time_stamp
    integer    **参数解释**:
    开始时间戳。
    **取值范围**:
    不涉及。
  statistics.[N].end_time_stamp
    integer    **参数解释**:
    结束时间戳。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "statistics": [],
  "total_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
