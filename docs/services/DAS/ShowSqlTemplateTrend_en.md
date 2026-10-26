# ShowSqlTemplateTrend

Query SQL template trend

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/fullsql/query-sql-tpl-trend`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_at
    required    integer    query    End time, Unix timestamp, in milliseconds
  --instance_id
    required    string    query    Instance ID, unique identifier of the instance
  --start_at
    required    integer    query    Start time, Unix timestamp, in milliseconds
  --interval_millis
    optional    integer    query    Aggregation milliseconds
  --node_id
    optional    string    query    Node ID, unique identifier of the instance node
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ShowSqlTemplateTrend --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowSqlTemplateTrend --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_at": 1,
    "instance_id": "value",
    "interval_millis": 1,
    "node_id": "value",
    "start_at": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ShowSqlTemplateTrend --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  interval_millis
    integer    Aggregation milliseconds
  item_list.[N].execute_at
    integer    Execution time ms
  item_list.[N].query_time_in500ms
    integer    Number of items taking 500ms
  item_list.[N].query_time_in100ms
    integer    Number of items taking 100ms
  item_list.[N].query_time_in1s
    integer    Number of items taking 1s
  item_list.[N].query_time_over1s
    integer    Number of items taking more than 1s
  item_list.[N].query_executions
    integer    Total count
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
