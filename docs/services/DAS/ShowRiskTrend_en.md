# ShowRiskTrend

query risk trend

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/tenant-panel/query-risk-trend`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine_type
    required    string    query    database type
  --from
    required    integer    query    start time (Unix timestamp, milliseconds)
  --metric_code
    required    string    query    metric code
  --to
    required    integer    query    end time (Unix timestamp, milliseconds)
```

## Examples

1. Run `hcloud DAS ShowRiskTrend --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowRiskTrend --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "engine_type": "value",
    "from": 1,
    "metric_code": "value",
    "to": 1
  }
}
```

```bash
hcloud DAS ShowRiskTrend --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  metric_code
    string    metric code
  metric.series.[N]
    array<number>    numeric value
  metric.timestamps.[N]
    array<integer>    timestamp
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
