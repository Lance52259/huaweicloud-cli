# ExportSlowSqlTemplatesDetails

After this function is enabled, the slow SQL template list is exported. Free instance only supports viewing data within the last hour. The maximum query interval is one day.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/slow-sql-templates`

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
  --db_name
    optional    string    query    Database name
  --limit
    optional    integer    query    Number of records displayed on each page. The default value is **20** and the maximum value is **100**.
  --offset
    optional    integer    query    Offset. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. **0**, indicating that the query starts from the first piece of data. The value cannot be a negative number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ExportSlowSqlTemplatesDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ExportSlowSqlTemplatesDetails --skeleton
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
    "datastore_type": "value",
    "db_name": "value",
    "end_at": 1,
    "limit": 1,
    "offset": 1,
    "start_at": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ExportSlowSqlTemplatesDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  slow_sql_templates.[N].sql_template
    string    SQL template
  slow_sql_templates.[N].sql_template_id
    string    SQL template ID
  slow_sql_templates.[N].sql_sample
    string    SQL sample
  slow_sql_templates.[N].sql_sample_user
    string    SQL sample execute user
  slow_sql_templates.[N].db_names.[N]
    array<string>    Database name
  slow_sql_templates.[N].execute_count
    integer    Number of executions
  slow_sql_templates.[N].avg_execute_time
    number    Average execution duration (ms)
  slow_sql_templates.[N].max_execute_time
    number    Max. execution duration (ms)
  slow_sql_templates.[N].avg_lock_wait_time
    number    Average lock wait time (ms)
  slow_sql_templates.[N].max_lock_wait_time
    number    Max. lock wait time (ms)
  slow_sql_templates.[N].avg_rows_examined
    number    Average rows scanned
  slow_sql_templates.[N].max_rows_examined
    number    Max. number of rows scanned
  slow_sql_templates.[N].avg_rows_sent
    number    Average number of rows returned
  slow_sql_templates.[N].max_rows_sent
    number    Max. number of rows returned
  total_count
    integer    Total slow query log templates
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "slow_sql_templates": [
    {
      "avg_execute_time": 5.000509315066868,
      "avg_lock_wait_time": 0,
      "avg_rows_examined": 0,
      "avg_rows_sent": 1,
      "db_names": [
        "db_01"
      ],
      "execute_count": 27,
      "max_execute_time": 5.008123874664307,
      "max_lock_wait_time": 0,
      "max_rows_examined": 0,
      "max_rows_sent": 1,
      "sql_sample": "select sleep(5);\\n",
      "sql_sample_user": "root[root]",
      "sql_template": "SELECT sleep(?);",
      "sql_template_id": "1D7880577913B207"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
