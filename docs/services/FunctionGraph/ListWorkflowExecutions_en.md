# ListWorkflowExecutions

This API is used to query the instances of a flow.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/workflows/{{workflow_id}}/executions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workflow_id
    required    string    path    Flow ID.
  --end_time
    optional    string    query    Query end time (UTC). If the end time is not specified, it is three days later than the start time. If neither of them is set, data of the last three days is queried by default.
  --limit
    optional    integer    query    Number of items displayed on each page. The maximum value is 200. Excessive records will not be returned.
  --offset
    optional    integer    query    Offset of pagination. The default value is 0.
    A value less than 0 will be taken as 0.
  --start_time
    optional    string    query    Query start time (UTC). If the start time is not specified, it is three days earlier than the end time.
  --status
    optional    string    query    Instance status.
```

## Examples

1. Run `hcloud FunctionGraph ListWorkflowExecutions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph ListWorkflowExecutions --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value",
    "workflow_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value",
    "status": "value"
  }
}
```

```bash
hcloud FunctionGraph ListWorkflowExecutions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  executions.[N].workflow_id
    string    Flow ID.
  executions.[N].workflow_urn
    string    Flow URN. Format:urn:fss:<region_id>:<project_id>:workflow:\<package\>:<workflow_name>:\<version\>Currently, package and version can only be set to default and latest, respectively.
  executions.[N].execution_id
    string    Flow instance ID.
  executions.[N].status
    string    Flow instance execution status.
  executions.[N].begin_time
    string    Flow instance creation time (UTC), in the format yyyy-MM-ddTHH:mm:ssZ.
  executions.[N].end_time
    string    Flow instance end time (UTC), in the format yyyy-MM-ddTHH:mm:ssZ.
  executions.[N].last_update_time
    string    Flow instance last update time (UTC), in the format yyyy-MM-ddTHH:mm:ssZ.
  executions.[N].created_by
    string    Flow instance creator.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
