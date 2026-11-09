# UpdateInstanceParam

This API is used to modify parameters of a DDM instance.

- Service: DDM (DDM)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/configurations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language. The default language is Chinese. zh-cn indicates the language is Chinese. en-us indicates the language is English.
  --instance_id
    required    string    path    DDM instance ID.
  --values.bind_table
    optional    string    body    Data association among multiple sharded tables. The optimizer processes JOIN operations at the MySQL layer based on these associations. The format is [{tb.col1,tb2.col2},{tb.col2,tb3.col1},...].
  --values.character_set_server
    optional    string    body    DDM server's character set. To store emoticons, set both this parameter and the character set on RDS to utf8mb4. To modify the character set, you must change the collation of the DDM server accordingly.
  --values.collation_server
    optional    string    body    Collation on the DDM server. To modify the collation, you must modify the server's character set accordingly.
  --values.concurrent_execution_level
    optional    string    body    Concurrency level of scanning table shards in a logical table. DATA_NODE: indicates that database shards are scanned in parallel and table shards in each database shard are scanned in serial. RDS_INSTANCE:  indicates that RDS instances are scanned in parallel and shards in each DB instance are scanned in serial. PHY_TABLE: indicates that all table shards are scanned in parallel.
  --values.connection_idle_timeout
    optional    string    body    Number of seconds the server waits for activity on a connection before closing it. The value ranges from 60 to 28800. The default value is 28800, indicating that the server waits for 28800 seconds before closing a connection.
  --values.enable_table_recycle
    optional    string    body    Whether the table recycle bin is enabled.
  --values.insert_to_load_data
    optional    string    body    Whether constant values can be inserted by executing the LOAD DATA statement.
  --values.live_transaction_timeout_on_shutdown
    optional    string    body    Timeout limit of an in-transit transaction, in seconds. The value ranges from 0 to 100. The default value is 1, indicating that the server waits for 1 second before closing the connection.
  --values.long_query_time
    optional    string    body    Minimum duration of a query to be logged as slow, in seconds. The value ranges from 0.01 to 10. The default value is 1, indicating that the query is considered as a slow query if its execution duration is greater than or equal to 1 second.
  --values.max_allowed_packet
    optional    string    body    Maximum size of a packet or any generated intermediate string. The packet message buffer is initialized to net_buffer_length bytes, but can grow up to max_allowed_packet bytes if required. This value is small by default, to catch large (and possibly incorrect) packets. The value must be a multiple of 1024. The value ranges from 1024 to 1073741824. The default value is 16777216.
  --values.max_backend_connections
    optional    string    body    Maximum of concurrent RDS client connections allowed per DDM instance. When this parameter is set to 0 (default), the maximum concurrent connections from a DDM node to an RDS instance is: (RDS instance's maximum connections - 20)/DDM nodes. The value ranges from 0 to 10000000.
  --values.max_connections
    optional    string    body    Concurrent connections allowed per DDM instance, which depends on the class and quantity of associated RDS instances. The default value is 20000. The value ranges from 10 to 40000, indicating that the maximum of concurrent connections cannot exceed 40,000.
  --values.min_backend_connections
    optional    string    body    Minimum concurrent connections from a DDM node to an RDS instance. The default value is 10. The value ranges from 0 to 10000000.
  --values.not_from_pushdown
    optional    string    body    Whether the SELECT statements that do not contain any FROM clauses are pushed down.
  --values.seconds_behind_master
    optional    string    body    Threshold in seconds of the replication lag between a primary RDS instance to its read replica. The value ranges from 0 to 7200. The default value is 30, indicating that the time for data replication between the primary RDS instance and its read replicas cannot exceed 30 seconds. If the time exceeds 30 seconds, the data read requests are no longer forwarded to the read replicas.
  --values.sql_audit
    optional    string    body    Whether SQL audit is enabled.
  --values.sql_execute_timeout
    optional    string    body    Number of seconds to wait for a SQL statement to execute before it times out. The value ranges from 100 to 28800. The default value is 28800, indicating that the SQL statement times out if its execution time is greater than or equal to 28,800 seconds.
  --values.support_ddl_binlog_hint
    optional    string    body    Whether a binlog hint is added to each DDL statement.
  --values.transaction_policy
    optional    string    body    Transactions supported by DDM. XA transaction, which attempts to ensure atomicity and isolation. FREE transaction, which is a best-effort commit transaction that allows data to be written to multiple shards, without impacting performance. FREE transactions do not ensure atomicity. NO_DTX transaction, which is a single-shard transaction.
  --values.ultimate_optimize
    optional    string    body    Whether the SQL execution plan is optimized based on parameter values.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM UpdateInstanceParam --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM UpdateInstanceParam --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "values": {
      "bind_table": "[{tb.col1,tb2.col2},{tb.col2,tb3.col1}]",
      "character_set_server": "gbk",
      "collation_server": "utf8_unicode_ci",
      "concurrent_execution_level": "RDS_INSTANCE",
      "connection_idle_timeout": "28800",
      "enable_table_recycle": "OFF",
      "insert_to_load_data": "OFF",
      "live_transaction_timeout_on_shutdown": "1",
      "long_query_time": "1",
      "max_allowed_packet": "16777216",
      "max_backend_connections": "1000",
      "max_connections": "20000",
      "min_backend_connections": "10",
      "not_from_pushdown": "OFF",
      "seconds_behind_master": "30",
      "sql_audit": "OFF",
      "sql_execute_timeout": "28800",
      "support_ddl_binlog_hint": "OFF",
      "transaction_policy": "XA",
      "ultimate_optimize": "OFF"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDM UpdateInstanceParam --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  configId
    string    Parameter group ID.
  configName
    string    Parameter template name.
  jobId
    string    Task ID.
  needRestart
    boolean    Whether the instance needs to be restarted.
  nodeList
    string    Node list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configId": null,
  "configName": null,
  "jobId": "9fe84a77-6a6b-4b03-9a3e-db910a548657",
  "needRestart": "false",
  "nodeList": null
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
