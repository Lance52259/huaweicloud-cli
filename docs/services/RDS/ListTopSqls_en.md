# ListTopSqls

Querying Top SQL-related Information.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/top-sqls`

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
    required    string    path    instance ID
  --limit
    optional    integer    query    Number of top records. A maximum of 15 records are supported.
  --offset
    optional    integer    query    -
  --sort_dir
    optional    string    query    Sorting rules:
    desc: descending order
    asc: ascending order
  --sort_key
    optional    string    query    Sorting Field:
    avg_cpu_time: average CPU time
    total_cpu_time: total CPU time
    total_duration_time: total execution time
    avg_duration_time: average execution time
    total_rows: total number of rows
    avg_rows: average number of rows
    total_logical_reads: total logical reads
    avg_logical_reads: average logical reads
  --statement
    optional    string    query    Search the text content.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListTopSqls --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListTopSqls --skeleton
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
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "statement": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListTopSqls --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "avg_cpu_time_top_values": [
    {
      "data_type": "AvgWorkerTime",
      "id": "0xb1a8d62fcf665755",
      "value": "294.98"
    }
  ],
  "avg_duration_time_top_values": [
    {
      "data_type": "AvgDuration",
      "id": "0xd9bfe0aeb1b674bf",
      "value": "968.88"
    }
  ],
  "avg_logical_top_values": [
    {
      "data_type": "AvgLogicalReads",
      "id": "0xe2d481769b70e309",
      "value": "81663.00"
    }
  ],
  "avg_rows_top_values": [
    {
      "data_type": "AvgReturnRows",
      "id": "0xe2d481769b70e309",
      "value": "1428.00"
    }
  ],
  "list": [
    {
      "avg_cpu_time": "294.98",
      "avg_cpu_time_percent": "0.9999",
      "avg_duration_time": "779.92",
      "avg_duration_time_percent": "1.0000",
      "avg_logical_reads": "75564.00",
      "avg_logical_reads_percent": "1.0000",
      "avg_logical_write": "41.00",
      "avg_logical_write_percent": "1.0000",
      "avg_physical_reads": "1083.00",
      "avg_physical_reads_percent": "1.0000",
      "avg_rows": "134.00",
      "avg_rows_percent": "1.0000",
      "db_name": "test",
      "execution_count": "1",
      "execution_count_percent": "1.0000",
      "id": "0xb1a8d62fcf665755",
      "last_execution_time": "2025-08-03 10:49:02.267",
      "query": "select * from ::fn_trace_getinfo(default)",
      "statement": "select * from ::fn_trace_getinfo(default)",
      "total_cpu_time": "294",
      "total_cpu_time_percent": "1.0000",
      "total_duration_time": "779",
      "total_duration_time_percent": "1.0000",
      "total_logical_reads": "75564",
      "total_logical_reads_percent": "1.0000",
      "total_logical_write": "41",
      "total_logical_write_percent": "1.0000",
      "total_physical_reads": "1083",
      "total_physical_reads_percent": "1.0000",
      "total_rows": "134",
      "total_rows_percent": "1.0000"
    }
  ],
  "total_count": 1,
  "total_cpu_time_top_values": [
    {
      "data_type": "TotalWorkerTime",
      "id": "0xcb9a020ae719df11",
      "value": "988334.79"
    }
  ],
  "total_duration_time_top_values": [
    {
      "data_type": "TotalDuration",
      "id": "0xcb9a020ae719df11",
      "value": "1003770.19"
    }
  ],
  "total_logical_reads_top_values": [
    {
      "data_type": "TotalLogicalReads",
      "id": "0xcb9a020ae719df11",
      "value": "50701726.00"
    }
  ],
  "total_rows_top_values": [
    {
      "data_type": "TotalReturnRows",
      "id": "0x84798563b8b1721c",
      "value": "1742768.00"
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
