# ExportTopSqlTemplatesDetails

After TopSQL is enabled, the top SQL template list is exported. Only paid instances are supported. The maximum query interval is one hour.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/top-sql-templates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type
  --instance_id
    required    string    path    Instance ID
  --datastore_type
    required    string    query    Database type. MySQL and GaussDB(for MySQL) are supported.
  --end_at
    required    integer    query    End time, which is in the format of unix_timestamp. The unit is millisecond.
  --start_at
    required    integer    query    Start time, which is in the format of unix_timestamp. The unit is millisecond.
  --asc
    optional    boolean    query    Sorting order (true:ascending order; false:descending order)
  --limit
    optional    integer    query    Number of records displayed on each page. The default value is **20** and the maximum value is **100**.
  --node_id
    optional    string    query    Node ID
  --offset
    optional    integer    query    Offset. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. **0**, indicating that the query starts from the first piece of data. The value cannot be a negative number.
  --sort
    optional    string    query    Sorting fields (executeNum: number of execution times, totalCost: total duration, avgCost: average duration, totalScan: total number of scanned rows, avgScan: average number of scanned lines)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ExportTopSqlTemplatesDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ExportTopSqlTemplatesDetails --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "asc": true,
    "datastore_type": "value",
    "end_at": 1,
    "limit": 1,
    "node_id": "value",
    "offset": 1,
    "sort": "value",
    "start_at": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ExportTopSqlTemplatesDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  top_sql_templates.[N].sql_template
    string    SQL template
  top_sql_templates.[N].sql_sample_string
    string    SQL sample
  top_sql_templates.[N].sql_type
    string    SQL type
  top_sql_templates.[N].db_name
    string    Database name
  top_sql_templates.[N].execute_num
    integer    Total executions
  top_sql_templates.[N].total_cost
    number    Total duration (ms)
  top_sql_templates.[N].avg_cost
    number    Average duration (ms)
  top_sql_templates.[N].avg_rows_sent
    number    Average rows returned
  top_sql_templates.[N].avg_rows_affected
    number    Average rows affected
  top_sql_templates.[N].avg_lock_time
    number    Average lock wait time (ms)
  top_sql_templates.[N].total_rows_examined
    number    Total scanned rows
  top_sql_templates.[N].avg_rows_examined
    number    Average rows scanned
  top_sql_templates.[N].total_cost_ratio
    string    Total duration (%)
  top_sql_templates.[N].total_examined_ratio
    string    Scanned rows (%)
  top_sql_templates.[N].execute_num_ratio
    string    Executions (%)
  total_count
    integer    Total SQL templates
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "top_sql_templates": [
    {
      "avg_cost": 5000.266666666666,
      "avg_lock_time": 0,
      "avg_rows_affected": 0,
      "avg_rows_examined": 0,
      "avg_rows_sent": 1,
      "db_name": "db_01",
      "execute_num": 30,
      "execute_num_ratio": "23.81%",
      "sql_sample_string": "select sleep(5)",
      "sql_template": "SELECT sleep(?)",
      "sql_type": "select",
      "total_cost": 150008,
      "total_cost_ratio": "100.00%",
      "total_examined_ratio": "-",
      "total_rows_examined": 0
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
