# ListSearchLogs

This API is used to obtain search data.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/search/logs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --dataspace_id
    required    string    body    Data space ID.
  --from
    required    integer    body    Query start time.
  --limit
    required    integer    body    Number of returned raw logs. The maximum value is 500.
  --offset
    required    integer    body    Query offset.
  --pipe_id
    required    string    body    Data pipeline ID.
  --query
    required    string    body    Query statement.
  --sort
    required    string    body    Whether to sort the results by time. The options are **asc** (ascending order) and **desc** (descending order). The default value is **desc**.
  --to
    required    integer    body    Query end time.
```

## Examples

1. Run `hcloud SecMaster ListSearchLogs/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListSearchLogs/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "dataspace_id": "value",
    "from": 1,
    "limit": 1,
    "offset": 1,
    "pipe_id": "value",
    "query": "value",
    "sort": "value",
    "to": 1
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster ListSearchLogs/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  analysis_results.datarows.[N].[N]
    array<string>    Data rows, which are sorted by field type list.
  analysis_results.schema.[N].alias
    string    Field alias.
  analysis_results.schema.[N].name
    string    Field name.
  analysis_results.schema.[N].type
    string    Field type. The options are boolean, byte, short, integer, long, float, half_float, scaled_float, double, keyword, text, date, ip, binary, object, and nested.
  analysis_results.size
    integer    Number of returned statistical analysis results.
  analysis_results.total
    integer    Total number of statistical analysis results.
  count
    integer    Number of query results.
  results.[N].data_source
    object    Raw log content.
  results.[N].timestamp
    integer    Data receiving time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "analysis_results": {
    "datarows": [
      [
        1,
        null
      ],
      [
        2,
        "value"
      ]
    ],
    "schema": [
      {
        "alias": "key_alias1",
        "name": "key1",
        "type": "long"
      },
      {
        "name": "key2",
        "type": "string"
      }
    ],
    "size": 10,
    "total": 100
  },
  "count": 1,
  "results": [
    {
      "data_source": {
        "key1": -1,
        "key2": 1.2,
        "key3": {
          "key4": true,
          "key5": "value5"
        }
      },
      "timestamp": 1584883694354
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
