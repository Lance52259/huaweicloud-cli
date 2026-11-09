# ShowSparkSql

查看SparkSql作业的详细信息，此接口为同步接口。包括作业状态、SQL内容、执行参数等，调用成功后直接返回作业详细信息。可通过[执行SparkSql作业](RunSparkSql.xml)接口创建作业，通过[查询SparkSql作业列表](ListSparkSqls.xml)接口查询作业列表。


- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/spark-sqls/{{statement_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --statement_id
    required    string    path    **参数解释**：statement id。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、下划线。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud AIDataLake ShowSparkSql --cli-profile=profileName --statement_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  endpoint_name
    string    **参数解释**：端点名称，用于指定SparkSql执行环境。
    **取值范围**：只能由英文小写字母、数字及中划线组成，以英文小写字母开头，以英文小写字母或数字结尾，且长度为1~63个字符。
  client_token
    string    **参数解释**：SparkSql作业事务ID，用于防止重复提交。
    **取值范围**：采用UUID格式，长度为36个字符，例如：xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx。
  catalog_context.catalog_name
    string    **参数解释**：Catalog名称，用于指定作业使用的数据目录。
    **取值范围**：长度不超过128个字符。
  catalog_context.database_name
    string    **参数解释**：默认数据库名称，用于指定作业使用的数据库。
    **取值范围**：长度不超过128个字符。
  statement
    string    **参数解释**：用户SQL语句，用于执行数据查询、数据操作等任务。
    **取值范围**：长度不超过500000个字符。
  parameters.[N].key
    string    **参数解释**：占位符的键，用于在SQL语句中标识参数位置。例如：SQL语句中的${key}。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128个字符。
    **默认取值**：不涉及。
  parameters.[N].value
    string    **参数解释**：占位符的值，用于替换SQL语句中的占位符。根据value_type的不同，值的格式也不同。
    - STRING：字符串，例如：“xxx”。
    - DECIMAL：定点数，例如：“12.1”。
    - INTEGER：整数，例如：“13”。
    - DATE：日期时间戳，例如：“1779188276372”。
    - TIMESTAMP：时间戳，例如：“1779188276372”。
    **取值范围**：长度为1~512个字符。
    **默认取值**：不涉及。
  parameters.[N].value_type
    string    **参数解释**：占位符类型，用于标识占位符值的数据类型。
    **约束限制**：不涉及。
    **取值范围**：
      - STRING：字符串类型。
      - DECIMAL：定点数类型。
      - INTEGER：整型类型。
      - DATE：日期类型。
      - TIMESTAMP：时间类型。
    **默认取值**：STRING。
  statement_type
    string    **参数解释**：SQL作业类型，用于标识作业的类型。
    **取值范围**：
    - DDL：创建修改删除元数据类型的作业、DESC/SHOW等语句。
    - DCL：权限授权与回收类型的作业。
    - DQL：查询语句SELECT。
    - DML：向表追加、删除、更新新数据类型的作业。
  statement_id
    string    **参数解释**：SparkSql作业的ID，用于唯一标识一次SparkSql作业执行。
    **取值范围**：采用UUID格式，长度为36个字符，例如：80ceaaff-3cfc-4162-a56f-70031ea4fa91。
  state
    string    **参数解释**：SparkSql作业的状态，用于标识作业的执行状态。
    **取值范围**：
    - QUEUED：排队中。
    - RUNNING：运行中。
    - CANCELING：取消中。
    - CANCELED：已取消。
    - FAILED：运行失败。
    - QUEUED_TIMEOUT：排队超时。
    - RUNNING_TIMEOUT：运行超时。
    - SUCCEED：运行成功。
  error.message
    string    **参数解释**：SparkSql错误描述，用于说明错误的具体原因。
    **取值范围**：长度为1~1024个字符，例如：表不存在。
  error.sql_state
    string    **参数解释**：SparkSql错误码，用于标识错误的类型。
    **取值范围**：采用标准SQL错误码格式，例如：42P01。
  error.error_class
    string    **参数解释**：SparkSql错误类型，用于标识错误的分类。
    **取值范围**：长度为1~128个字符，例如：SCHEMA_ALREADY_EXISTS。
  error.line
    integer    **参数解释**：报错行号，用于定位SQL语句中的错误位置。
    **取值范围**：大于0的整数，例如：2。
  error.start_position
    integer    **参数解释**：报错起始位置，用于定位SQL语句中错误的起始字符位置。
    **取值范围**：大于0的整数，例如：2。
  spark_config.{*}
    string    **参数解释**：用户自定义Spark参数配置，用于配置作业执行时的Spark参数。
  image.release_version
    string    **参数解释**：SparkSql集群的版本信息(AIDalake.xxx(Sparkx.xx.x,JRExx.x))。
    **取值范围**：长度为1~512个字符。
  image.image_version_type
    string    **参数解释**：SparkSql集群使用的镜像版本类型。
    **取值范围**：
    - STABLE：稳定。
    - RECOMMEND：推荐。
    - BETA：测试。
  result.result_format
    string    **参数解释**：查询类SQL结果格式，用于指定结果的存储格式。
    **取值范围**：csv、arrow。
  result.result_path
    string    **参数解释**：查询类SQL结果的OBS路径，用于存储SQL查询的结果数据。
    **取值范围**：采用OBS路径格式，例如：obs://bucket/aidatalake/workspace_xxx/spark/endpoint_xxx/jobs/sql_result/{statement_id}/result.csv。
  result.result_records
    integer    **参数解释**：查询结果行数，表示SQL查询返回的数据行数。
  result.result_bytes
    integer    **参数解释**：查询结果字节数，表示SQL查询返回的数据大小。
  result.execution_profile_path
    string    **参数解释**：作业执行计划的存储路径，用于存储作业的执行计划信息。
    **取值范围**：采用OBS路径格式，例如：obs://bucket/aidatalake/workspace_xxx/spark/endpoint_xxx/jobs/sql_profile/{statement_id}/。
  metric_statistics.bad_records
    integer    **参数解释**：脏数据行数，用于标识处理过程中发现的错误数据行数。
    **取值范围**：大于等于0的整数。
  metric_statistics.input_bytes
    integer    **参数解释**：读取数据字节数，用于标识作业读取的数据量。
    **取值范围**：大于等于0的整数，单位为字节。
  metric_statistics.input_records
    integer    **参数解释**：读取数据行数，用于标识作业读取的数据记录数。
    **取值范围**：大于等于0的整数。
  metric_statistics.output_bytes
    integer    **参数解释**：输出数据字节数，用于标识作业输出的数据量。
    **取值范围**：大于等于0的整数，单位为字节。
  metric_statistics.output_records
    integer    **参数解释**：输出数据行数，用于标识作业输出的数据记录数。
    **取值范围**：大于等于0的整数。
  metric_statistics.cpu_time
    integer    **参数解释**：计算使用CPU秒数，用于标识作业消耗的计算资源。
    **取值范围**：大于等于0的整数，单位为秒。
  timeout.queued_timeout
    integer    **参数解释**：作业排队超时时间，单位为分钟。如果超过此时间作业仍未开始运行，则作业会被标记为排队超时并失败。
    **取值范围**：10~180分钟。
  timeout.running_timeout
    integer    **参数解释**：作业运行超时时间，单位为分钟。如果超过此时间作业仍未运行结束，则作业会被取消并标记为运行超时。
    **取值范围**：10~720分钟。
  log_url
    string    **参数解释**：日志OBS归档路径，用于存储作业执行的日志信息。包括：result（sql运行结果）、metric_statistics（SQL运行指标统计）、timeout（sql超时时间）、error（错误信息）。
    **取值范围**：采用OBS路径格式，例如：obs://bucket/aidatalake/workspace_xxx/spark/endpoint_xxx/jobs/logs/2026_04_27/{job_id}/spark.log。
  create_time
    integer    **参数解释**：作业创建时间，用于标识作业的创建时间戳。
    **取值范围**：大于等于0的整数，单位为毫秒。
  start_time
    integer    **参数解释**：作业开始运行时间，用于标识作业开始执行的时间戳。
    **取值范围**：大于等于0的整数，单位为毫秒。
  end_time
    integer    **参数解释**：作业结束时间，用于标识作业完成执行的时间戳。
    **取值范围**：大于等于0的整数，单位为毫秒。
  create_user.user_id
    string    **参数解释**：创建作业的用户ID，用于标识作业创建者。
    **取值范围**：长度为1~256个字符，不涉及字符类型限制。
  create_user.user_name
    string    **参数解释**：创建作业的用户名称，用于标识作业创建者。
    **取值范围**：长度为1~256个字符，不涉及字符类型限制。
  labels.[N].key
    string    **参数解释**：标签的键，用于标识标签的类型或类别。
    **取值范围**：长度为1~128个字符。
  labels.[N].value
    string    **参数解释**：标签的值，用于标识标签的具体内容或属性。
    **取值范围**：长度为1~128个字符。
  shared_spark_ui.url
    string    **参数解释**：共享链接凭证。
    **约束限制**：不涉及。
    **取值范围**：共享URL格式，长度为1~1024个字符。
    **默认取值**：不涉及。
  shared_spark_ui.expired_at
    integer    **参数解释**：过期时间时间戳，共享链接使用到该时间之后不可用，毫秒。
    **约束限制**：毫秒时间戳。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "catalog_context": {
    "catalog_name": "hive_catalog",
    "database_name": "default"
  },
  "client_token": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
  "create_time": 1698776400000,
  "create_user": {
    "user_id": "user123",
    "user_name": "admin"
  },
  "end_time": 1698776700000,
  "endpoint_name": "spark-endpoint-01",
  "labels": [
    {
      "key": "env",
      "value": "production"
    }
  ],
  "log_url": "obs://zdf-test/aidatalake/workspace_a1b2c3d4/spark/endpoint_e5f6g7h8/jobs/logs/2026_04_27/sql-engine-6c98db52/spark.log",
  "metric_statistics": {
    "bad_records": 0,
    "cpu_time": 3000,
    "input_bytes": 1048576,
    "input_records": 1000,
    "output_bytes": 524288,
    "output_records": 500
  },
  "parameters": [
    {
      "key": "id_param",
      "value": "12345",
      "value_type": "INTEGER"
    }
  ],
  "result": {
    "execution_profile_path": "obs://zdf-test/aidatalake/workspace_a1b2c3d4/spark/endpoint_e5f6g7h8/jobs/sql_profile/6c98db52-cac2-4ff1-9a91-b7793e95557d/",
    "result_format": "csv",
    "result_path": "obs://zdf-test/aidatalake/workspace_a1b2c3d4/spark/endpoint_e5f6g7h8/jobs/sql_result/6c98db52-cac2-4ff1-9a91-b7793e95557d/result.csv"
  },
  "shared_spark_ui": {
    "expired_at": 1698780000000,
    "url": "https://xxx.region.myhuaweicloud.com/v2/workspaces/{workspace_id}/spark-sqls/{statement_id}/shared-spark-ui?token=xxx"
  },
  "spark_config": {
    "spark.executor.cores": "2",
    "spark.executor.memory": "4g"
  },
  "start_time": 1698776450000,
  "state": "SUCCEED",
  "statement": "SELECT * FROM table_name LIMIT 100",
  "statement_id": "6c98db52-cac2-4ff1-9a91-b7793e95557d",
  "statement_type": "DQL",
  "timeout": {
    "queued_timeout": 180,
    "running_timeout": 720
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.01011001",
  "error_msg": "Invalid parameter statement",
  "solution_msg": "Please check the input parameters according to the documentation(statement for spark sql)."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
