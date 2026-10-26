# ListInstanceTopSlowLog

Querying the List of Top Slow SQL Statements of an Instance

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/top-slow-log`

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
    required    string    path    Instance ID
  --end_at
    required    integer    query    End time, which is in the format of unix_timestamp. The unit is millisecond.
  --num
    required    integer    query    TOP num
  --start_at
    required    integer    query    Start time, which is in the format of unix_timestamp. The unit is millisecond.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListInstanceTopSlowLog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListInstanceTopSlowLog --skeleton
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
hcloud DAS ListInstanceTopSlowLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  top_execute_slow_logs.[N].template_id
    string    SQL template ID
  top_execute_slow_logs.[N].template
    string    SQL template
  top_execute_slow_logs.[N].databases.[N]
    array<string>    database name
  top_execute_slow_logs.[N].times
    integer    execute times
  top_execute_slow_logs.[N].avg_query_time
    number    Average Execution Time
  top_execute_slow_logs.[N].max_query_time
    number    Maximum Execution Time
  top_execute_slow_logs.[N].avg_rows_examined
    number    Average Number of Scanned Rows
  top_execute_slow_logs.[N].sum_rows_examined
    number    Total Number of Scanned Rows
  top_execute_slow_logs.[N].avg_rows_sent
    number    Average Rows Returned
  top_avg_query_time_slow_logs.[N].template_id
    string    SQL template ID
  top_avg_query_time_slow_logs.[N].template
    string    SQL template
  top_avg_query_time_slow_logs.[N].databases.[N]
    array<string>    database name
  top_avg_query_time_slow_logs.[N].times
    integer    execute times
  top_avg_query_time_slow_logs.[N].avg_query_time
    number    Average Execution Time
  top_avg_query_time_slow_logs.[N].max_query_time
    number    Maximum Execution Time
  top_avg_query_time_slow_logs.[N].avg_rows_examined
    number    Average Number of Scanned Rows
  top_avg_query_time_slow_logs.[N].sum_rows_examined
    number    Total Number of Scanned Rows
  top_avg_query_time_slow_logs.[N].avg_rows_sent
    number    Average Number of Scanned Rows
  top_max_query_time_slow_logs.[N].template_id
    string    SQL template ID
  top_max_query_time_slow_logs.[N].template
    string    SQL template
  top_max_query_time_slow_logs.[N].databases.[N]
    array<string>    database name
  top_max_query_time_slow_logs.[N].times
    integer    execute times
  top_max_query_time_slow_logs.[N].avg_query_time
    number    Average Execution Time
  top_max_query_time_slow_logs.[N].max_query_time
    number    Maximum Execution Time
  top_max_query_time_slow_logs.[N].avg_rows_examined
    number    Average Number of Scanned Rows
  top_max_query_time_slow_logs.[N].sum_rows_examined
    number    Total Number of Scanned Rows
  top_max_query_time_slow_logs.[N].avg_rows_sent
    number    Average Number of Scanned Rows
  rows_examined_exceeding.[N].template_id
    string    SQL template ID
  rows_examined_exceeding.[N].template
    string    SQL template
  rows_examined_exceeding.[N].databases.[N]
    array<string>    database name
  rows_examined_exceeding.[N].times
    integer    execute times
  rows_examined_exceeding.[N].avg_query_time
    number    Average Execution Time
  rows_examined_exceeding.[N].max_query_time
    number    Maximum Execution Time
  rows_examined_exceeding.[N].avg_rows_examined
    number    Average Number of Scanned Rows
  rows_examined_exceeding.[N].sum_rows_examined
    number    Maximum Execution Time
  rows_examined_exceeding.[N].avg_rows_sent
    number    Average Number of Scanned Rows
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rows_examined_exceeding": [],
  "top_avg_query_time_slow_logs": [
    {
      "avg_query_time": 6.429124786740258,
      "avg_rows_examined": 0,
      "avg_rows_sent": 1,
      "databases": [],
      "max_query_time": 10,
      "sum_rows_examined": 0,
      "template": "SELECT sleep(?);",
      "template_id": "1D7880577913B207",
      "times": 21
    }
  ],
  "top_execute_slow_logs": [
    {
      "avg_query_time": 6.429124786740258,
      "avg_rows_examined": 0,
      "avg_rows_sent": 1,
      "databases": [],
      "max_query_time": 10,
      "sum_rows_examined": 0,
      "template": "SELECT sleep(?);",
      "template_id": "1D7880577913B207",
      "times": 21
    }
  ],
  "top_max_query_time_slow_logs": [
    {
      "avg_query_time": 6.429124786740258,
      "avg_rows_examined": 0,
      "avg_rows_sent": 1,
      "databases": [],
      "max_query_time": 10,
      "sum_rows_examined": 0,
      "template": "SELECT sleep(?);",
      "template_id": "1D7880577913B207",
      "times": 21
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
