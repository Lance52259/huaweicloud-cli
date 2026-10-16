# ShowWorkFlowMetric

This API is used to query the metrics of a function flow.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/workflow-statistic/{{workflow_urn}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workflow_urn
    required    string    path    Flow URN. Format:urn:fss:<region_id>:<project_id>:workflow:\<package\>:<workflow_name>:\<version\>Currently, package and version can only be set to default and latest, respectively.
  --end_time
    optional    string    query    Timestamp of the end time, precise to milliseconds.
  --period
    optional    string    query    Time period, in minutes.
  --start_time
    optional    string    query    Timestamp of the start time, precise to milliseconds.
```

## Examples

1. Run `hcloud FunctionGraph ShowWorkFlowMetric --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph ShowWorkFlowMetric --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value",
    "workflow_urn": "value"
  },
  "query": {
    "end_time": "value",
    "period": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud FunctionGraph ShowWorkFlowMetric --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count.[N].timestamp
    integer    Timestamp.
  count.[N].value
    number    Value.
  duration.[N].timestamp
    integer    Timestamp.
  duration.[N].value
    number    Value.
  fail_count.[N].timestamp
    integer    Timestamp.
  fail_count.[N].value
    number    Value.
  running_count.[N].timestamp
    integer    Timestamp.
  running_count.[N].value
    number    Value.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
