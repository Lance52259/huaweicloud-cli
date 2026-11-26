# ShowInstanceTopSlowLog

Ins Get Top Slow Log New

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/tenant-panel/{{instance_id}}/get-top-slow-log`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --end_at
    required    integer    query    end time (Unix timestamp, milliseconds)
  --num
    required    integer    query    TOP count
  --start_at
    required    integer    query    start time (Unix timestamp, milliseconds)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ShowInstanceTopSlowLog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowInstanceTopSlowLog --skeleton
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
    "end_at": 1,
    "num": 1,
    "start_at": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ShowInstanceTopSlowLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  collect_slow_log
    boolean    slow SQL collection switch
  top_execute_slow_logs.[N].template_id
    string    Template ID
  top_execute_slow_logs.[N].template
    string    SQL template
  top_execute_slow_logs.[N].databases.[N]
    array<string>    Database name
  top_execute_slow_logs.[N].times
    integer    execution count
  top_execute_slow_logs.[N].avg_query_time
    number    average execution time
  top_execute_slow_logs.[N].max_query_time
    number    maximum execution time
  top_execute_slow_logs.[N].avg_rows_examined
    number    average scanned rows
  top_execute_slow_logs.[N].max_rows_examined
    number    maximum scanned rows
  top_execute_slow_logs.[N].sum_rows_examined
    number    total scanned rows
  top_execute_slow_logs.[N].avg_rows_sent
    number    average returned rows
  top_execute_slow_logs.[N].max_rows_sent
    number    maximum returned rows
  top_avg_query_time_slow_logs.[N].template_id
    string    Template ID
  top_avg_query_time_slow_logs.[N].template
    string    SQL template
  top_avg_query_time_slow_logs.[N].databases.[N]
    array<string>    Database name
  top_avg_query_time_slow_logs.[N].times
    integer    execution count
  top_avg_query_time_slow_logs.[N].avg_query_time
    number    average execution time
  top_avg_query_time_slow_logs.[N].max_query_time
    number    maximum execution time
  top_avg_query_time_slow_logs.[N].avg_rows_examined
    number    average scanned rows
  top_avg_query_time_slow_logs.[N].max_rows_examined
    number    maximum scanned rows
  top_avg_query_time_slow_logs.[N].sum_rows_examined
    number    total scanned rows
  top_avg_query_time_slow_logs.[N].avg_rows_sent
    number    average returned rows
  top_avg_query_time_slow_logs.[N].max_rows_sent
    number    maximum returned rows
  top_max_query_time_slow_logs.[N].template_id
    string    Template ID
  top_max_query_time_slow_logs.[N].template
    string    SQL template
  top_max_query_time_slow_logs.[N].databases.[N]
    array<string>    Database name
  top_max_query_time_slow_logs.[N].times
    integer    execution count
  top_max_query_time_slow_logs.[N].avg_query_time
    number    average execution time
  top_max_query_time_slow_logs.[N].max_query_time
    number    maximum execution time
  top_max_query_time_slow_logs.[N].avg_rows_examined
    number    average scanned rows
  top_max_query_time_slow_logs.[N].max_rows_examined
    number    maximum scanned rows
  top_max_query_time_slow_logs.[N].sum_rows_examined
    number    total scanned rows
  top_max_query_time_slow_logs.[N].avg_rows_sent
    number    average returned rows
  top_max_query_time_slow_logs.[N].max_rows_sent
    number    maximum returned rows
  rows_examined_exceeding.[N].template_id
    string    Template ID
  rows_examined_exceeding.[N].template
    string    SQL template
  rows_examined_exceeding.[N].databases.[N]
    array<string>    Database name
  rows_examined_exceeding.[N].times
    integer    execution count
  rows_examined_exceeding.[N].avg_query_time
    number    average execution time
  rows_examined_exceeding.[N].max_query_time
    number    maximum execution time
  rows_examined_exceeding.[N].avg_rows_examined
    number    average scanned rows
  rows_examined_exceeding.[N].max_rows_examined
    number    maximum scanned rows
  rows_examined_exceeding.[N].sum_rows_examined
    number    total scanned rows
  rows_examined_exceeding.[N].avg_rows_sent
    number    average returned rows
  rows_examined_exceeding.[N].max_rows_sent
    number    maximum returned rows
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
