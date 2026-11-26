# ListSparkSqls

查询工作空间下SparkSql作业列表，此接口为同步接口。支持按作业状态、创建时间、SQL片段等条件进行过滤查询，调用成功后直接返回作业列表数据。可通过[查看SparkSql作业详情](ShowSparkSql.xml)接口查看作业详细信息。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/spark-sqls`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --create_time_after
    optional    integer    query    **参数解释**：用于查询创建时间在该时间点之后的作业。
    **约束限制**：不涉及。
    **取值范围**：采用unix时间戳格式，单位为毫秒，最小值为1764061598000。
    **默认取值**：不涉及。
  --create_time_before
    optional    integer    query    **参数解释**：用于查询创建时间在该时间点之前的作业。
    **约束限制**：不涉及。
    **取值范围**：采用unix时间戳格式，单位为毫秒，最小值为1764061598000。
    **默认取值**：不涉及。
  --create_user_id
    optional    string    query    **参数解释**：作业创建者ID，用于按创建者过滤作业。
    **约束限制**：不涉及。
    **取值范围**：长度为1~256个字符。
    **默认取值**：不涉及。
  --create_user_name
    optional    string    query    **参数解释**：作业创建者名称，用于按创建者精确过滤作业。
    **约束限制**：不涉及。
    **取值范围**：长度为1~256个字符。
    **默认取值**：不涉及。
  --endpoint_name
    optional    string    query    **参数解释**：端点名称，用于指定查询的SparkSql执行环境。
    **约束限制**：不涉及。
    **取值范围**：只能由英文小写字母、数字及中划线组成，以英文小写字母开头，以英文小写字母或数字结尾，且长度为1~63个字符。
    **默认取值**：不涉及。
  --labels
    optional    string    query    **参数解释**：作业标签，用于按标签过滤作业。格式为“key=value”，其中“=”需要URL编码为“%3D”。
    **约束限制**：不涉及。
    **取值范围**：长度为1~1024个字符。
    **默认取值**：不涉及。
  --limit
    optional    integer    query    **参数解释**：查询记录数，用于指定返回的作业数量。
    **约束限制**：不涉及。
    **取值范围**：1~100。
    **默认取值**：10。
  --marker
    optional    string    query    **参数解释**：作业ID游标位置，用于分页查询。
    **约束限制**：不涉及。
    **取值范围**：采用UUID格式，长度为36个字符。
    **默认取值**：首次查询可不传或传空字符串，后续查询传入上次返回的next_marker值。
  --page_reverse
    optional    boolean    query    **参数解释**：是否反向分页查询。默认为false，表示正向分页查询。
    当设置为true时，表示查询上一页数据，需要配合marker参数使用。
  --statement
    optional    string    query    **参数解释**：SQL片段，用于模糊查询包含指定SQL片段的作业。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128个字符。
    **默认取值**：不涉及。
  --statement_id
    optional    string    query    **参数解释**：SparkSql作业ID，用于查询指定作业。
    **约束限制**：不涉及。
    **取值范围**：只能由英文字母（不区分大小写）、数字、下划线及中划线组成，且长度为1~64个字符。
    **默认取值**：不涉及。
  --statement_types
    optional    array    query    **参数解释**：作业类型列表，用于按作业类型过滤作业。
    **约束限制**：数组元素数量不能超过4个。
  --states
    optional    array    query    **参数解释**：SparkSql作业的状态列表，用于按状态过滤作业。
    **约束限制**：数组元素数量不能超过10个。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake ListSparkSqls --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ListSparkSqls --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "create_time_after": 1,
    "create_time_before": 1,
    "create_user_id": "value",
    "create_user_name": "value",
    "endpoint_name": "value",
    "labels": "value",
    "limit": 1,
    "marker": "value",
    "page_reverse": true,
    "statement": "value",
    "statement_id": "value",
    "statement_types": [
      "value1"
    ],
    "states": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake ListSparkSqls --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page_info.next_marker
    string    **参数解释**：下一页游标，用于标识下一页数据的起始位置。为空表示没有更多数据。
    **取值范围**：采用UUID格式，长度为36个字符，例如：6c98db52-cac2-4ff1-9a91-b7793e95557d。
  page_info.previous_marker
    string    **参数解释**：上一页游标，用于标识上一页数据的起始位置。为空表示当前页是第一页。
    **取值范围**：采用UUID格式，长度为36个字符。
  page_info.current_count
    integer    **参数解释**：当前页数据条数，用于标识当前返回的数据数量。
    **取值范围**：大于等于0的整数，最大不超过100。
  statements.[N].statement_id
    string    **参数解释**：SparkSql作业的ID，用于唯一标识一次SparkSql作业执行。
    **取值范围**：采用UUID格式，长度为36个字符，例如：80ceaaff-3cfc-4162-a56f-70031ea4fa91。
  statements.[N].client_token
    string    **参数解释**：SparkSql作业事务ID，用于防止重复提交。
    **取值范围**：采用UUID格式，长度为36个字符，例如：xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx。
  statements.[N].endpoint_name
    string    **参数解释**：端点名称，用于指定SparkSql执行环境。
    **取值范围**：只能由英文小写字母、数字及中划线组成，以英文小写字母开头，以英文小写字母或数字结尾，且长度为1~63个字符。
  statements.[N].catalog_context.catalog_name
    string    **参数解释**：Catalog名称，用于指定作业使用的数据目录。
    **取值范围**：长度不超过128个字符。
  statements.[N].catalog_context.database_name
    string    **参数解释**：默认数据库名称，用于指定作业使用的数据库。
    **取值范围**：长度不超过128个字符。
  statements.[N].statement
    string    **参数解释**：用户SQL语句，用于执行数据查询、数据操作等任务。
    **取值范围**：长度不超过500000个字符。
  statements.[N].parameters.[N].key
    string    **参数解释**：占位符的键，用于在SQL语句中标识参数位置。例如：SQL语句中的${key}。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128个字符。
    **默认取值**：不涉及。
  statements.[N].parameters.[N].value
    string    **参数解释**：占位符的值，用于替换SQL语句中的占位符。根据value_type的不同，值的格式也不同。
    - STRING：字符串，例如：“xxx”。
    - DECIMAL：定点数，例如：“12.1”。
    - INTEGER：整数，例如：“13”。
    - DATE：日期时间戳，例如：“1779188276372”。
    - TIMESTAMP：时间戳，例如：“1779188276372”。
    **取值范围**：长度为1~512个字符。
    **默认取值**：不涉及。
  statements.[N].parameters.[N].value_type
    string    **参数解释**：占位符类型，用于标识占位符值的数据类型。
    **约束限制**：不涉及。
    **取值范围**：
      - STRING：字符串类型。
      - DECIMAL：定点数类型。
      - INTEGER：整型类型。
      - DATE：日期类型。
      - TIMESTAMP：时间类型。
    **默认取值**：STRING。
  statements.[N].state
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
  statements.[N].statement_type
    string    **参数解释**：SQL作业类型，用于标识作业的类型。
    **取值范围**：
    - DDL：创建修改删除元数据类型的作业、DESC/SHOW等语句。
    - DCL：权限授权与回收类型的作业。
    - DQL：查询语句SELECT。
    - DML：向表追加、删除、更新新数据类型的作业。
  statements.[N].error.message
    string    **参数解释**：SparkSql错误描述，用于说明错误的具体原因。
    **取值范围**：长度为1~1024个字符，例如：表不存在。
  statements.[N].error.sql_state
    string    **参数解释**：SparkSql错误码，用于标识错误的类型。
    **取值范围**：采用标准SQL错误码格式，例如：42P01。
  statements.[N].error.error_class
    string    **参数解释**：SparkSql错误类型，用于标识错误的分类。
    **取值范围**：长度为1~128个字符，例如：SCHEMA_ALREADY_EXISTS。
  statements.[N].error.line
    integer    **参数解释**：报错行号，用于定位SQL语句中的错误位置。
    **取值范围**：大于0的整数，例如：2。
  statements.[N].error.start_position
    integer    **参数解释**：报错起始位置，用于定位SQL语句中错误的起始字符位置。
    **取值范围**：大于0的整数，例如：2。
  statements.[N].result.result_format
    string    **参数解释**：查询类SQL结果格式，用于指定结果的存储格式。
    **取值范围**：csv、arrow。
  statements.[N].result.result_path
    string    **参数解释**：查询类SQL结果的OBS路径，用于存储SQL查询的结果数据。
    **取值范围**：采用OBS路径格式，例如：obs://bucket/aidatalake/workspace_xxx/spark/endpoint_xxx/jobs/sql_result/{statement_id}/result.csv。
  statements.[N].result.result_records
    integer    **参数解释**：查询结果行数，表示SQL查询返回的数据行数。
  statements.[N].result.result_bytes
    integer    **参数解释**：查询结果字节数，表示SQL查询返回的数据大小。
  statements.[N].result.execution_profile_path
    string    **参数解释**：作业执行计划的存储路径，用于存储作业的执行计划信息。
    **取值范围**：采用OBS路径格式，例如：obs://bucket/aidatalake/workspace_xxx/spark/endpoint_xxx/jobs/sql_profile/{statement_id}/。
  statements.[N].metric_statistics.bad_records
    integer    **参数解释**：脏数据行数，用于标识处理过程中发现的错误数据行数。
    **取值范围**：大于等于0的整数。
  statements.[N].metric_statistics.input_bytes
    integer    **参数解释**：读取数据字节数，用于标识作业读取的数据量。
    **取值范围**：大于等于0的整数，单位为字节。
  statements.[N].metric_statistics.input_records
    integer    **参数解释**：读取数据行数，用于标识作业读取的数据记录数。
    **取值范围**：大于等于0的整数。
  statements.[N].metric_statistics.output_bytes
    integer    **参数解释**：输出数据字节数，用于标识作业输出的数据量。
    **取值范围**：大于等于0的整数，单位为字节。
  statements.[N].metric_statistics.output_records
    integer    **参数解释**：输出数据行数，用于标识作业输出的数据记录数。
    **取值范围**：大于等于0的整数。
  statements.[N].metric_statistics.cpu_time
    integer    **参数解释**：计算使用CPU秒数，用于标识作业消耗的计算资源。
    **取值范围**：大于等于0的整数，单位为秒。
  statements.[N].log_url
    string    **参数解释**：日志OBS归档路径，用于存储作业执行日志。
    **取值范围**：采用OBS路径格式，例如：obs://bucket/aidatalake/workspace_xxx/spark/endpoint_xxx/jobs/logs/2026_04_27/sql-engine-{statement_id}/spark.log。
  statements.[N].create_time
    integer    **参数解释**：作业创建时间，采用unix时间戳格式。
    **取值范围**：单位为毫秒。
  statements.[N].start_time
    integer    **参数解释**：作业开始运行时间，采用unix时间戳格式。
    **取值范围**：单位为毫秒。
  statements.[N].end_time
    integer    **参数解释**：作业结束时间，采用unix时间戳格式。
    **取值范围**：单位为毫秒。
  statements.[N].create_user.user_id
    string    **参数解释**：创建作业的用户ID，用于标识作业创建者。
    **取值范围**：长度为1~256个字符，不涉及字符类型限制。
  statements.[N].create_user.user_name
    string    **参数解释**：创建作业的用户名称，用于标识作业创建者。
    **取值范围**：长度为1~256个字符，不涉及字符类型限制。
  statements.[N].spark_config.{*}
    string    **参数解释**：用户自定义Spark参数配置。Map中的key为Spark配置项名称（如spark.executor.memory），value为对应的配置值，key和value均为字符串，单个长度不超过10240个字符。
  statements.[N].labels.[N].key
    string    **参数解释**：标签的键，用于标识标签的类型或类别。
    **取值范围**：长度为1~128个字符。
  statements.[N].labels.[N].value
    string    **参数解释**：标签的值，用于标识标签的具体内容或属性。
    **取值范围**：长度为1~128个字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 2,
    "next_marker": "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
  },
  "statements": [
    {
      "catalog_context": {
        "catalog_name": "hive_catalog",
        "database_name": "default"
      },
      "client_token": "019f2601-c9b5-7d94-80f1-b9d3185433fe",
      "create_time": 1698776400000,
      "create_user": {
        "user_id": "user123",
        "user_name": "admin"
      },
      "endpoint_name": "spark-endpoint-01",
      "log_url": "obs://zdf-test/aidatalake/workspace_a1b2c3d4/spark/endpoint_e5f6g7h8/jobs/logs/2026_06_01/sql-engine-6c98db52/spark.log",
      "start_time": 1698776500000,
      "state": "RUNNING",
      "statement": "SELECT * FROM table_name LIMIT 100",
      "statement_id": "6c98db52-cac2-4ff1-9a91-b7793e95557d",
      "statement_type": "DQL"
    },
    {
      "catalog_context": {
        "catalog_name": "hive_catalog",
        "database_name": "db01"
      },
      "client_token": "01928d08-b96b-71fb-95ce-cce0789db8de",
      "create_time": 1782898538890,
      "create_user": {
        "user_id": "user456",
        "user_name": "admin"
      },
      "endpoint_name": "spark-sql-01",
      "log_url": "obs://zdf-test/aidatalake/workspace_a1b2c3d4/spark/endpoint_e5f6g7h8/jobs/logs/2026_06_01/sql-engine-01928d08/spark.log",
      "start_time": 1782898615461,
      "state": "RUNNING",
      "statement": "select * from inventory limit 10",
      "statement_id": "01928d08-b98a-73ce-91df-a7a0dc984207",
      "statement_type": "DQL"
    }
  ]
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
