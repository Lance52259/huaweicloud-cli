# ShowMetricThreshold

get metric threshold

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/tenant-panel/get-metric-threshold`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine_type
    required    string    body    database engine type
  --metric_names.[N]
    required    array<string>    body    metric name
```

## Examples

1. Run `hcloud DAS ShowMetricThreshold --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowMetricThreshold --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "engine_type": "value",
    "metric_names": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ShowMetricThreshold --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  engine_type
    string    database type
  items.[N].metric_code
    string    metric code
  items.[N].metric_name
    string    metric name
  items.[N].threshold
    number    threshold
  items.[N].unit
    string    unit
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "engine_type": "string",
  "items": [
    "string"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
