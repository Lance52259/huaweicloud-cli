# ListCharts

This interface is used to query log stream charts.

- Service: LTS (LTS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/groups/{{log_group_id}}/streams/{{log_stream_id}}/charts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --log_group_id
    required    string    path    Log group ID
  --log_stream_id
    required    string    path    Log stream ID
  --limit
    optional    integer    query    Data volume per page. The maximum value is 100.
  --offset
    optional    integer    query    Queries the cursor. The initial value is 0. The value is obtained from the previous return value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS ListCharts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS ListCharts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "log_group_id": "value",
    "log_stream_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud LTS ListCharts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  config
    object    Chart Configuration Details
  config.canSearch
    boolean    Whether to enable the search function.
  config.canSort
    boolean    Indicates whether to enable sorting.
  config.pageSize
    integer    Number of displays per page
  id
    string    id
  log_group_id
    string    Log group ID
  log_group_name
    string    Log Group Name
  log_stream_id
    string    Log group ID
  log_stream_name
    string    Log Stream Name
  sql
    string    SQL statement
  title
    string    Chart Name
  type
    string    Chart Type
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "config": {
    "canSearch": true,
    "canSort": true,
    "pageSize": 0
  },
  "id": "string",
  "log_group_id": "string",
  "log_group_name": "string",
  "log_stream_id": "string",
  "log_stream_name": "string",
  "sql": "string",
  "title": "string",
  "type": "table"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
