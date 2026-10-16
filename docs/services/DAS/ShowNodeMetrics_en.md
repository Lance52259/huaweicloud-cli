# ShowNodeMetrics

Query

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/metrics/{{node_id}}/query`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --node_id
    required    string    path    Node ID
  --end_time
    required    integer    body    end time, Unix timestamp, unit: milliseconds
  --metric_names.[N]
    required    array<string>    body    CES metric name list
  --start_time
    required    integer    body    start time, Unix timestamp, unit: milliseconds
  --node_id
    optional    string    body    Node ID
```

## Examples

1. Run `hcloud DAS ShowNodeMetrics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowNodeMetrics --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "end_time": 1,
    "metric_names": [
      {}
    ],
    "node_id": "value",
    "start_time": 1
  },
  "path": {
    "node_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ShowNodeMetrics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  metrics.[N].instance_id
    string    Instance ID
  metrics.[N].node_id
    string    Node ID
  metrics.[N].series.[N]
    array<number>    Metric
  metrics.[N].timestamps.[N]
    array<integer>    timestamp
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "metrics": [
    {
      "instance_id": "string",
      "node_id": "string",
      "series": [
        0
      ],
      "timestamps": [
        0
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
