# ListCharts

This interface is used to query log stream charts.

- Service: LTS (LTS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/groups/{{log_group_id}}/streams/{{log_stream_id}}/charts`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud LTS ListCharts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS ListCharts --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud LTS ListCharts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
