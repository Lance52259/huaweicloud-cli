# ShowReplayResults

获取录制回放结果数据，包括：回放基于时间维度统计信息，异常SQL及统计结果、慢SQL及统计结果

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/replay-results`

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
  --type
    required    string    query    结果类型。取值：
    - shard_statistics：回放概览基于时间维度统计信息。
    - slow_sql：慢SQL详情。
    - error_sql： 回放异常SQL详情。
    - slow_sql_template：慢SQL统计信息。 
    - error_sql_template：异常SQL统计信息。
    - replaying_sql：正在回放SQL详情。
    - error_classification：回放异常SQL分类。
    - sql_result_inconsistent：回放库和镜像库里面SQL执行结果不一致详情。
    - replayed_sql：流量回放已回放SQL统计信息。
    - ugo_error_sql：ugo转换失败信息。
    - sql_object_statistic：SQL对象统计信息。
    - archive_capture_data：录制产生文件的SQL data数据。
  --end_time
    optional    string    query    查询数据的结束时间，在type为shard_statistics、slow_sql、error_sql时必填
  --error_type
    optional    string    query    错误分类，type=error_sql/error_sql_template时生效，根据错误分类过滤数据。
  --is_sample
    optional    boolean    query    是否查询样例true/false，type=slow_sql/error_sql时生效，值为true时只查询一条样例数据。
  --limit
    optional    integer    query    分页查询数据表当前页数据总量，在type为slow_sql、error_sql、slow_sql_template、error_sql_template必填
  --offset
    optional    integer    query    分页查询数据表当前超始偏移量, 在type为slow_sql、error_sql、slow_sql_template、error_sql_template必填
  --sort_dir
    optional    string    query    排序规则，取值如下：
    - asc：升序
    - desc：降序
  --sort_key
    optional    string    query    返回结果按该关键字排序（slow_sql_template支持count，maxLatency、avgLatency关键字，error_sql_template支持count关键字）
  --sql_template_md5
    optional    string    query    sql模板md5，type=slow_sql/error_sql时生效，根据模板过滤对应的异常SQL和慢SQL，该值为本接口type=slow_sql_template/error_sql_template时的返回字段。
  --start_time
    optional    string    query    查询数据的起始时间，在type为shard_statistics、slow_sql、error_sql时必填
  --target_name
    optional    string    query    回放数据库名称，用于在一致性回放策略场景，过滤目标库与源库镜像库回放结果。参数非必须，不提供则默认查询所有数据，其取值如下：
    - target：查询目标库回放结果
    - target_mirror：查询源库镜像库回放结果
```

## 请求示例

1. 执行 `hcloud DRS ShowReplayResults/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ShowReplayResults/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "error_type": "value",
    "is_sample": true,
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "sql_template_md5": "value",
    "start_time": "value",
    "target_name": "value",
    "type": "value"
  }
}
```

```bash
hcloud DRS ShowReplayResults/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    数据总量
  shard_statics.[N].time
    string    回放时间点
  shard_statics.[N].total
    integer    SQL总量
  shard_statics.[N].finish
    integer    SQL执行量
  shard_statics.[N].abnormal
    integer    SQL异常量
  shard_statics.[N].slow
    integer    慢SQL数量
  slow_sqls.[N].object_type
    string    SQL语句类型
    取值：SELECT, INSERT, DELETE, UPDATE, DDL
  slow_sqls.[N].slow_sql
    string    SQL语句
  slow_sqls.[N].old_time
    string    源库执行耗时
  slow_sqls.[N].replay_time
    string    目标库回放执行耗时
  slow_sql_templates.[N].sql_template
    string    SQL语句模板
  slow_sql_templates.[N].sql_template_md5
    string    SQL语句模板MD5
  slow_sql_templates.[N].target_name
    string    目标库别名
  slow_sql_templates.[N].schema_name
    string    schema名称
  slow_sql_templates.[N].query_type
    string    SQL类型
    取值：SELECT, INSERT, DELETE, UPDATE, DDL
  slow_sql_templates.[N].min_latency
    integer    SQL执行最小耗时
  slow_sql_templates.[N].max_latency
    integer    SQL执行最大耗时
  slow_sql_templates.[N].avg_latency
    integer    SQL执行平均耗时
  slow_sql_templates.[N].total_latency
    integer    SQL执行总的耗时
  slow_sql_templates.[N].target_type
    string    目标库类型
  slow_sql_templates.[N].count
    integer    SQL数量
  error_sqls.[N].object_type
    string    SQL类型
  error_sqls.[N].abnormal_sql
    string    SQL语句
  error_sqls.[N].abnormal_info
    string    异常原因描述
  error_sql_templates.[N].sql_template
    string    SQL模板
  error_sql_templates.[N].sql_template_md5
    string    SQL模板MD5
  error_sql_templates.[N].target_name
    string    目标库昵称
  error_sql_templates.[N].schema_name
    string    schema名称
  error_sql_templates.[N].query_type
    string    SQL类型
    取值：SELECT, INSERT, DELETE, UPDATE, DDL
  error_sql_templates.[N].target_type
    string    目标库类型
    取值：mysql,taurusha,sqlserver,postgresql,ddm,mongodb,awsdocumentdb,hwmongodb,hwpostgresql,oracle,taurus,gaussdb,kafka,mrsKafka,cassandra,dynamo,dws,gaussdbv5,gaussdbv5ha,gaussmongodb,multigaussdbv5,dmq,gaussdbt,gaussdbtha,gaussdb300,elasticsearch,db2,tidb,redis,gaussredis,rediscluster,mariadb,oceanbase,informix,gaussdbv1,gausscassandra,geminidynamo,dds,tauruslite
  error_sql_templates.[N].count
    integer    归类的SQL数量
  replaying_sqls.[N].schema_name
    string    库名或shema名称
  replaying_sqls.[N].sql_statement
    string    SQL语句
  replaying_sqls.[N].latency
    integer    原始执行耗时
  replaying_sqls.[N].execute_latency
    integer    回放执行耗时
  replaying_sqls.[N].status
    string    执行状态
    取值：INIT，RUNNING，FAILED，PAUSE，SUCCESS，FINISHED
  replaying_sqls.[N].client
    string    客户端IP
  replaying_sqls.[N].connection_id
    string    连接ID
  replaying_sqls.[N].replay_start_time
    string    回放开始时间
  error_classifications.[N].target_name
    string    目标库标识
  error_classifications.[N].error_type
    string    异常SQL分类
  error_classifications.[N].error_cnt
    string    异常SQL数量
  error_classifications.[N].error_template_cnt
    string    异常SQL模板数量
  compare_results.[N].sql_template
    string    SQL模板
  compare_results.[N].sql_template_md5
    string    SQL模板MD5哈希值
  compare_results.[N].sql_params
    string    SQL参数
  compare_results.[N].target_content
    string    目标库内容
  compare_results.[N].mirror_content
    string    镜像库内容
  compare_results.[N].create_time
    string    创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_classifications": null,
  "error_sql_templates": null,
  "error_sqls": null,
  "replaying_sqls": [
    {
      "execute_latency": 0,
      "latency": 0,
      "replay_start_time": "2024-04-23T12:07:53Z",
      "schema_name": "db",
      "sql_statement": "select * from preple where id = 1",
      "status": "running"
    },
    {
      "execute_latency": 1,
      "latency": 0,
      "replay_start_time": "2024-04-23T12:07:53Z",
      "schema_name": "db",
      "sql_statement": "select * from preple where id = 1",
      "status": "running"
    }
  ],
  "shard_statics": null,
  "slow_sql_templates": null,
  "slow_sqls": null,
  "total_count": 2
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
