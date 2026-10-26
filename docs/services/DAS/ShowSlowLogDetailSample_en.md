# ShowSlowLogDetailSample

get slow log detail sample of specified SQL template

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/slow-log/get-slow-log-detail-sample`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --end_time
    required    integer    query    end time (Unix timestamp), unit: milliseconds
  --sql_template_id
    required    string    query    SQL template ID
  --start_time
    required    integer    query    start time (Unix timestamp), unit: milliseconds
  --db_name
    optional    string    query    Database name
  --with_db
    optional    string    query    whether database name is required
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ShowSlowLogDetailSample --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowSlowLogDetailSample --skeleton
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
    "db_name": "value",
    "end_time": 1,
    "sql_template_id": "value",
    "start_time": 1,
    "with_db": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ShowSlowLogDetailSample --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  sample.occurrence_time
    integer    execution time (sqlserver, mongodb: end time; other engines: start time) (Unix timestamp), unit: milliseconds
  sample.sql_template_id
    string    SQL template ID
  sample.original_sql
    string    original SQL statement
  sample.db_name
    string    Database name
  sample.client
    string    client
  sample.user
    string    user
  sample.execute_time
    number    execution duration (seconds)
  sample.lock_wait_time
    number    lock wait duration (seconds)
  sample.rows_examined
    integer    scanned rows
  sample.rows_sent
    integer    returned row count
  sample.tunable
    boolean    whether can be diagnosed and optimized
  sample.end_time
    integer    sqlserver: execution completion time (Unix timestamp), unit: milliseconds
  sample.app_name
    string    sqlserver: application name
  sample.rows_affected
    integer    sqlserver: affected rows
  sample.cpu_time
    number    sqlserver: CPU time (ms)
  sample.logical_reads
    integer    sqlserver: IO logical read
  sample.physical_reads
    integer    sqlserver: IO physical read
  sample.writes
    integer    sqlserver: IO write
  sample.sql_type
    string    SQL operation type
  sample.collection
    string    mongodb: database table
  sample.key_examined
    integer    mongodb: scanned index count
  sample.node_id
    string    Node ID
  sample.node_name
    string    node name
  sample.killed
    string    execution status
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
