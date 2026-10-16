# ListAnalysisResult

get analysis results

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/query-analysis-result`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --action
    required    string    body    action (relatedSqlAnalysis/slowSqlAnalysis)
  --datastore_type
    required    string    body    database engine type
  --end_time
    required    integer    body    end time (Unix timestamp), unit: milliseconds
  --start_time
    required    integer    body    start time (Unix timestamp), unit: milliseconds
  --metrics.[N]
    optional    array<string>    body    CES metric
  --node_id
    optional    string    body    Node ID
```

## Examples

1. Run `hcloud DAS ListAnalysisResult --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListAnalysisResult --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "datastore_type": "value",
    "end_time": 1,
    "metrics": [
      {}
    ],
    "node_id": "value",
    "start_time": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ListAnalysisResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    whether successful
  risk
    boolean    whether has risk
  data
    object    analysis data
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": null,
  "risk": false,
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
