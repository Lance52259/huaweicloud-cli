# ExportTopSqlTrendDetails

After this function is enabled, execution durations of a SQL statement are exported. Only paid instances are supported. The maximum query interval is six hours.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/top-sql-trend`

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
  --node_id
    optional    string    query    Node ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ExportTopSqlTrendDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ExportTopSqlTrendDetails --skeleton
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
    "end_at": 1,
    "node_id": "value",
    "start_at": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ExportTopSqlTrendDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  interval_millis
    integer    Interval between two time points in the list The interval is 10s in one hour, and 60s from one hour to six hours. The unit is millisecond.
  top_sql_trend_items.[N].execute_at
    integer    Execution aggregation time point, which is a timestamp in milliseconds, indicating a time range for statistics collected from **execute_at** to **execute_at** + **interval_millis**.
  top_sql_trend_items.[N].query_time_in_100ms
    integer    Execution duration less than 100 ms
  top_sql_trend_items.[N].query_time_in_500ms
    integer    Execution duration between 100 ms to 500 ms
  top_sql_trend_items.[N].query_time_in_1s
    integer    Execution duration between 500 ms to 1,000 ms
  top_sql_trend_items.[N].query_time_over_1s
    integer    Execution duration longer than 1,000 ms
  total_count
    integer    Data records generated in a specified period
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "interval_millis": 10000,
  "top_sql_trend_items": [
    {
      "execute_at": 1666702330000,
      "query_time_in_100ms": 3,
      "query_time_in_1s": 0,
      "query_time_in_500ms": 0,
      "query_time_over_1s": 1
    },
    {
      "execute_at": 1666702340000,
      "query_time_in_100ms": 2,
      "query_time_in_1s": 0,
      "query_time_in_500ms": 0,
      "query_time_over_1s": 2
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
