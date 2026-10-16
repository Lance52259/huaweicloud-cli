# ShowInstanceMetric

Show instance metric

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instance/query-instance-metric`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine_type
    required    string    body    Database engine type
  --infos.[N].instance_id
    required    string    body    Instance ID
  --metric_names.[N]
    required    array<string>    body    Metric name
```

## Examples

1. Run `hcloud DAS ShowInstanceMetric --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowInstanceMetric --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "engine_type": "value",
    "infos": [
      {
        "instance_id": "value"
      }
    ],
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
hcloud DAS ShowInstanceMetric --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  das_metric_infos.[N].instance_id
    string    Instance ID
  das_metric_infos.[N].threshold_index
    integer    threshold index
  das_metric_infos.[N].instance_status
    string    Instance status
  das_metric_infos.[N].timestamp
    integer    timestamp
  das_metric_infos.[N].metrics
    object    metrics
  das_metric_infos.[N].threshold_metrics
    object    threshold metrics
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
