# ShowTopObjects

Query top objects.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/ops/top/objects`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    instanceID
  --database_name
    optional    string    query    Database name
  --limit
    optional    integer    query    Records per page
  --offset
    optional    integer    query    Index position
  --order
    optional    string    query    Sorting Rules
  --top
    optional    integer    query    Number of top lines
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ShowTopObjects --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ShowTopObjects --skeleton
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
    "database_name": "value",
    "limit": 1,
    "offset": 1,
    "order": "value",
    "top": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ShowTopObjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  cur_time
    integer    Update Time
  top_object_list
    array    Details
  top_object_list.avg_elapsed_time
    string    Average execution time consumption.
  top_object_list.avg_logical_io
    string    Average logical I/O
  top_object_list.avg_logical_reads
    string    Average Logical Read
  top_object_list.avg_logical_writes
    string    Average logic writing
  top_object_list.avg_physical_reads
    string    Average physical read
  top_object_list.avg_rows
    string    Average Return Rows
  top_object_list.avg_worker_time
    string    Average CPU time consumed (unit ms)
  top_object_list.database_name
    string    Database name
  top_object_list.execution_count
    string    Execution count
  top_object_list.last_elapsed_time
    string    Recent execution time consumption.
  top_object_list.last_execution_time
    string    Recent Execution Time
  top_object_list.last_logical_io
    string    Recent Logical IOs
  top_object_list.last_logical_reads
    string    Recent logical reads
  top_object_list.last_logical_writes
    string    Recent logic writing
  top_object_list.last_physical_reads
    string    Recently, reading physics
  top_object_list.last_rows
    string    Recently returned to work
  top_object_list.last_worker_time
    string    Recent CPU time consumption (unit ms)
  top_object_list.max_elapsed_time
    string    Maximum execution time
  top_object_list.max_logical_io
    string    Maximum logical I/O
  top_object_list.max_logical_reads
    string    Maximum logical reads
  top_object_list.max_logical_writes
    string    Maximum logical write
  top_object_list.max_physical_reads
    string    Maximum physical read
  top_object_list.max_rows
    string    Maximum return line
  top_object_list.max_worker_time
    string    Maximum CPU time (in milliseconds)
  top_object_list.min_elapsed_time
    string    Minimum execution time consumption.
  top_object_list.min_logical_io
    string    Minimum logical I/O
  top_object_list.min_logical_reads
    string    Minimum logical read
  top_object_list.min_logical_writes
    string    Minimum logical write
  top_object_list.min_physical_reads
    string    Minimum physical read
  top_object_list.min_rows
    string    Minimum Return Line
  top_object_list.min_worker_time
    string    Minimum CPU time consumed (unit ms)
  top_object_list.object_id
    string    Object ID
  top_object_list.object_name
    string    Object Name
  top_object_list.object_type
    string    Object type
  top_object_list.plan_generation_num
    string    Number of times that an execution plan is obtained.
  top_object_list.row_id
    string    id
  top_object_list.schema_name
    string    Pattern
  top_object_list.sql_statement
    string    SQL text
  top_object_list.total_elapsed_time
    string    Total execution time taken.
  top_object_list.total_logical_io
    string    Total logical IO
  top_object_list.total_logical_reads
    string    Total logical reads
  top_object_list.total_logical_writes
    string    Total logical writing
  top_object_list.total_physical_reads
    string    Total physical reads
  top_object_list.total_rows
    string    Total Return Rows
  top_object_list.total_worker_time
    string    Total CPU time consumed (unit ms)
  top_object_overview_list
    array    Overview
  top_object_overview_list.avg_cpu_time
    number    Average CPU time consumed (unit ms)
  top_object_overview_list.avg_cpu_time_percentage
    number    Average CPU time consumption percentage.
  top_object_overview_list.avg_execution_time
    number    Average execution duration (unit ms)
  top_object_overview_list.avg_execution_time_percentage
    number    Average Execution Duration Percentage
  top_object_overview_list.avg_logical_io
    number    Average logical I/O
  top_object_overview_list.avg_logical_io_percentage
    number    Average logical I/O percentage
  top_object_overview_list.avg_logical_reads
    number    Average Logical Read
  top_object_overview_list.avg_logical_reads_percentage
    number    Average logical read percentage.
  top_object_overview_list.avg_logical_writes
    number    Average logic writing
  top_object_overview_list.avg_logical_writes_percentage
    number    Average logical write percentage.
  top_object_overview_list.avg_physical_reads
    number    Average physical read
  top_object_overview_list.avg_physical_reads_percentage
    number    Average Physical Read Percentage
  top_object_overview_list.avg_rows
    number    Average Return Rows
  top_object_overview_list.avg_rows_percentage
    number    Average percentage of returned rows.
  top_object_overview_list.database_name
    string    Database name
  top_object_overview_list.object_id
    string    Object ID
  top_object_overview_list.object_name
    string    Object Name
  top_object_overview_list.object_type
    string    Object type
  top_object_overview_list.row_id
    string    id
  top_object_overview_list.schema_name
    string    Pattern
  top_object_overview_list.total_cpu_time
    number    Total CPU time consumed (unit ms)
  top_object_overview_list.total_cpu_time_percentage
    number    Total CPU time consumption percentage.
  top_object_overview_list.total_execution_count
    number    Total number of executions
  top_object_overview_list.total_execution_time
    number    Total execution time (unit ms)
  top_object_overview_list.total_execution_time_percentage
    number    Total Execution Duration Percentage
  top_object_overview_list.total_logical_io
    number    Total logical I/O
  top_object_overview_list.total_logical_io_percentage
    number    Total logical I/O percentage.
  top_object_overview_list.total_logical_reads
    number    Total Logical Read
  top_object_overview_list.total_logical_reads_percentage
    number    Total Logical Read Percentage
  top_object_overview_list.total_logical_writes
    number    Overall Logic Writing
  top_object_overview_list.total_logical_writes_percentage
    number    Total logical write percentage.
  top_object_overview_list.total_physical_reads
    number    Total Physical Reads
  top_object_overview_list.total_physical_reads_percentage
    number    Total Physical Read Percentage
  top_object_overview_list.total_rows
    number    Total Return Rows
  top_object_overview_list.total_rows_percentage
    number    Total Return Rows Percentage
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cur_time": 0,
  "top_object_list": [
    {
      "avg_elapsed_time": "100",
      "avg_logical_io": "100",
      "avg_logical_reads": "100",
      "avg_logical_writes": "100",
      "avg_physical_reads": "100",
      "avg_rows": "5",
      "avg_worker_time": "1",
      "database_name": "test",
      "execution_count": "2",
      "last_elapsed_time": "100",
      "last_execution_time": "2025-10-13 19:53:59",
      "last_logical_io": "100",
      "last_logical_reads": "100",
      "last_logical_writes": "100",
      "last_physical_reads": "100",
      "last_rows": "5",
      "last_worker_time": "1",
      "max_elapsed_time": "100",
      "max_logical_io": "100",
      "max_logical_reads": "100",
      "max_logical_writes": "100",
      "max_physical_reads": "100",
      "max_rows": "5",
      "max_worker_time": "1",
      "min_elapsed_time": "100",
      "min_logical_io": "100",
      "min_logical_reads": "100",
      "min_logical_writes": "100",
      "min_physical_reads": "100",
      "min_rows": "5",
      "min_worker_time": "1",
      "object_id": "869578136",
      "object_name": "name",
      "object_type": "SQL_STORED_PROCEDURE",
      "plan_generation_num": "2",
      "row_id": "1",
      "schema_name": "dbo",
      "sql_statement": "SELECT TOP (1000) *  FROM [test].[dbo].[test0103a]",
      "total_elapsed_time": "100",
      "total_logical_io": "100",
      "total_logical_reads": "100",
      "total_logical_writes": "100",
      "total_physical_reads": "100",
      "total_rows": "5",
      "total_worker_time": "1"
    }
  ],
  "top_object_overview_list": [
    {
      "avg_cpu_time": 100,
      "avg_cpu_time_percentage": 0.5,
      "avg_execution_time": 100,
      "avg_execution_time_percentage": 0.5,
      "avg_logical_io": 1000,
      "avg_logical_io_percentage": 0.5,
      "avg_logical_reads": 1000,
      "avg_logical_reads_percentage": 0.5,
      "avg_logical_writes": 1000,
      "avg_logical_writes_percentage": 0.5,
      "avg_physical_reads": 1000,
      "avg_physical_reads_percentage": 0.5,
      "avg_rows": 500,
      "avg_rows_percentage": 0.5,
      "database_name": "test",
      "object_id": "456",
      "object_name": "cc",
      "object_type": "SQL_STORED_PROCEDURE",
      "row_id": "1",
      "schema_name": "dbo",
      "total_cpu_time": 100,
      "total_cpu_time_percentage": 0.5,
      "total_execution_count": 2,
      "total_execution_time": 100,
      "total_execution_time_percentage": 0.5,
      "total_logical_io": 200,
      "total_logical_io_percentage": 0.5,
      "total_logical_reads": 100,
      "total_logical_reads_percentage": 0.5,
      "total_logical_writes": 100,
      "total_logical_writes_percentage": 0.5,
      "total_physical_reads": 100,
      "total_physical_reads_percentage": 0.5,
      "total_rows": 100,
      "total_rows_percentage": 0.5
    }
  ]
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
