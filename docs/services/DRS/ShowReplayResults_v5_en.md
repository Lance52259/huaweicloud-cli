# ShowReplayResults

This API is used to obtain replay results, including time-based replay statistics, abnormal SQL details and statistics, and slow SQL details and statistics.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/{{job_id}}/replay-results`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
  --type
    required    string    query    Result type. The value can be one of the following:
    - shard_statistics: time-based replay overview statistics.
    - slow_sql: slow SQL details.
    - error_sql: abnormal SQL details.
    - slow_sql_template: slow SQL statistics.
    - error_sql_template: abnormal SQL statistics.
    - replaying_sql: Details about the SQL that is being replayed.
    - error_classification: Abnormal SQL category during replay.
  --end_time
    optional    string    query    End time of data query. This parameter is mandatory when **type** is set to **shard_statistics**, **slow_sql**, or **error_sql**.
  --error_type
    optional    string    query    Error category. This parameter is valid only when **type** is set to **error_sql** or **error_sql_template**. Data is filtered based on the error category.
  --is_sample
    optional    boolean    query    Specifies whether to query samples. The value can be **true** or **false**. This parameter is valid only when **type** is set to **slow_sql** or **error_sql**. If the value is true, only one sample data record is queried.
  --limit
    optional    integer    query    Number of data records on the current page in data pagination. This parameter is mandatory when **type** is set to **slow_sql**, **error_sql**, **slow_sql_template** or **error_sql_template**.
  --offset
    optional    integer    query    Start offset in data pagination. This parameter is mandatory when **type** is set to **slow_sql**, **error_sql**, **slow_sql_template** or **error_sql_template**.
  --sort_dir
    optional    string    query    Sorting type.
    - **asc**: ascending order
    - **desc**: descending order
  --sort_key
    optional    string    query    The keyword based on which the returned results are sorted. slow_sql_template supports keywords **count**, **maxLatency**, and **avgLatency**, and error_sql_template supports keyword **count**.
  --sql_template_md5
    optional    string    query    SQL template md5. This parameter is valid only when **type** is set to **slow_sql** or **error_sql**. Abnormal and slow SQL statements are filtered based on the template. The value is the returned field of the API when **type** is set to **slow_sql_template** or **error_sql_template**.
  --start_time
    optional    string    query    Start time of data query. This parameter is mandatory when **type** is set to **shard_statistics**, **slow_sql**, or **error_sql**.
  --target_name
    optional    string    query    Name of the replay database, which is used to filter the replay results of the destination database and source image database in the consistency replay policy scenario. This parameter is optional. If this parameter is not specified, all data is queried by default. The value can be:
    - target: Queries the replay result of the destination database.
    - target_mirror: Queries the replay result of the source mirror database.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ShowReplayResults/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ShowReplayResults/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ShowReplayResults/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total data records.
  shard_statics.[N].time
    string    Time point for replay.
  shard_statics.[N].total
    integer    Total SQLs.
  shard_statics.[N].finish
    integer    Executed SQLs.
  shard_statics.[N].abnormal
    integer    Abnormal SQLs.
  shard_statics.[N].slow
    integer    Slow SQLs.
  slow_sqls.[N].object_type
    string    SQL statement type.
    Values: **SELECT**, **INSERT**, **DELETE**, **UPDATE**, and **DDL**
  slow_sqls.[N].slow_sql
    string    SQL statement.
  slow_sqls.[N].old_time
    string    Execution duration on the source database.
  slow_sqls.[N].replay_time
    string    Execution duration on the destination database.
  slow_sql_templates.[N].sql_template
    string    SQL template.
  slow_sql_templates.[N].sql_template_md5
    string    SQL statement template MD5.
  slow_sql_templates.[N].target_name
    string    Destination database name.
  slow_sql_templates.[N].schema_name
    string    Schema name.
  slow_sql_templates.[N].query_type
    string    SQL type.
    Values: **SELECT**, **INSERT**, **DELETE**, **UPDATE**, and **DDL**
  slow_sql_templates.[N].min_latency
    integer    Minimum SQL execution duration.
  slow_sql_templates.[N].max_latency
    integer    Maximum SQL execution duration.
  slow_sql_templates.[N].avg_latency
    integer    Average SQL execution duration.
  slow_sql_templates.[N].total_latency
    integer    Total SQL execution duration.
  slow_sql_templates.[N].target_type
    string    Destination database type.
  slow_sql_templates.[N].count
    integer    Number of SQLs.
  error_sqls.[N].object_type
    string    SQL type.
  error_sqls.[N].abnormal_sql
    string    SQL statement.
  error_sqls.[N].abnormal_info
    string    Exception cause description.
  error_sql_templates.[N].sql_template
    string    SQL template.
  error_sql_templates.[N].sql_template_md5
    string    SQL template MD5.
  error_sql_templates.[N].target_name
    string    Destination database name.
  error_sql_templates.[N].schema_name
    string    Schema name.
  error_sql_templates.[N].query_type
    string    SQL type.
    Values: **SELECT**, **INSERT**, **DELETE**, **UPDATE**, and **DDL**
  error_sql_templates.[N].target_type
    string    Destination database type.
    Values: **mysql**, **taurusha**, **sqlserver**, **postgresql**, **ddm**, **mongodb**, **awsdocumentdb**, **hwmongodb**, **hwpostgresql**, **oracle**, **taurus**, **gaussdb**, **kafka**, **mrsKafka**, **cassandra**, **dynamo**, **dws**, **gaussdbv5**, **gaussdbv5ha**, **gaussmongodb**, **multigaussdbv5**, **dmq**, **gaussdbt**, **gaussdbtha**, **gaussdb300**, **elasticsearch**, **db2**, **tidb**, **redis**, **gaussredis**, **rediscluster**, **mariadb**, **oceanbase**, **informix**, **gaussdbv1**, **gausscassandra**, **geminidynamo**, **dds**, and **tauruslite**
  error_sql_templates.[N].count
    integer    Number of classified SQL statements.
  replaying_sqls.[N].schema_name
    string    Database or schema name.
  replaying_sqls.[N].sql_statement
    string    SQL statement.
  replaying_sqls.[N].latency
    integer    Original execution duration.
  replaying_sqls.[N].execute_latency
    integer    Replay execution duration.
  replaying_sqls.[N].status
    string    Execution status.
    Values: **INIT**, **RUNNING**, **FAILED**, **PAUSE**, **SUCCESS**, and **FINISHED**
  replaying_sqls.[N].client
    string    Client IP address.
  replaying_sqls.[N].connection_id
    string    Connection ID.
  replaying_sqls.[N].replay_start_time
    string    Replay start time.
  error_classifications.[N].target_name
    string    Destination database ID.
  error_classifications.[N].error_type
    string    Abnormal SQL category.
  error_classifications.[N].error_cnt
    string    Number of abnormal SQL statements.
  error_classifications.[N].error_template_cnt
    string    Number of abnormal SQL templates.
```

## Output Examples

### Successful response example (HTTP 200)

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
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10020000",
  "error_msg": "Incorrect parameter type."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
