# ShowSlowLogStatisticsNew

get slow log statistics information

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/slow-log/get-slow-log-statistics`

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
    required    integer    body    end time (Unix timestamp), unit: milliseconds
  --start_time
    required    integer    body    start time (Unix timestamp), unit: milliseconds
  --statistics_field
    required    string    body    statistics field, value range: nodeId, sqlType, dbName, collection, user, client
  --node_ids.[N]
    optional    array<string>    body    node ID list
  --sort_asc
    optional    boolean    body    sorting order (true: ascending, false: descending)
  --sort_field
    optional    string    body    Sort field
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ShowSlowLogStatisticsNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowSlowLogStatisticsNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": 1641081599000,
    "node_ids": [
      {}
    ],
    "sort_asc": true,
    "sort_field": "start_time",
    "start_time": 1640995200000,
    "statistics_field": "user"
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
hcloud DAS ShowSlowLogStatisticsNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  statistics_list.[N].execute_count
    integer    execution count
  statistics_list.[N].avg_execute_time
    number    average execution duration (s)
  statistics_list.[N].max_execute_time
    number    maximum execution duration (s)
  statistics_list.[N].avg_lock_wait_time
    number    average lock wait time (s)
  statistics_list.[N].max_lock_wait_time
    number    maximum lock wait time (s)
  statistics_list.[N].avg_rows_examined
    number    average scanned row count
  statistics_list.[N].max_rows_examined
    number    maximum scanned row count
  statistics_list.[N].avg_rows_sent
    number    average returned row count
  statistics_list.[N].max_rows_sent
    number    maximum returned row count
  statistics_list.[N].avg_key_examined
    number    average scanned index count
  statistics_list.[N].max_key_examined
    number    maximum scanned index count
  statistics_list.[N].node_id
    string    node ID, assigned when statistics by nodeId
  statistics_list.[N].node_name
    string    node name, assigned when statistics by nodeId
  statistics_list.[N].sql_type
    string    statement type, assigned when statistics by sqlType
  statistics_list.[N].db_name
    string    database name, assigned when statistics by dbName, collection
  statistics_list.[N].collection
    string    database table, assigned when statistics by collection
  statistics_list.[N].user
    string    username, assigned when statistics by user
  statistics_list.[N].client
    string    client, assigned when statistics by client
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "statistics_list": [
    {
      "avg_execute_time": 0,
      "avg_key_examined": 0,
      "avg_lock_wait_time": 0,
      "avg_rows_examined": 0,
      "avg_rows_sent": 0,
      "client": "string",
      "collection": "string",
      "db_name": "string",
      "execute_count": 0,
      "max_execute_time": 0,
      "max_key_examined": 0,
      "max_lock_wait_time": 0,
      "max_rows_examined": 0,
      "max_rows_sent": 0,
      "node_id": "string",
      "node_name": "string",
      "sql_type": "string",
      "user": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
