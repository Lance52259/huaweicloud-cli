# ShowSingleMetric

Query Single Metric New

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/tenant-panel/multi-nodes/single-metric`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_at
    required    integer    body    end time (Unix timestamp, milliseconds)
  --instance_infos.[N].datastore_type
    required    string    body    database type
  --instance_infos.[N].node_infos.[N].instance_id
    required    string    body    Instance ID
  --instance_infos.[N].node_infos.[N].node_ids.[N]
    required    array<string>    body    node ID list
  --metric_name
    required    string    body    metric name
  --start_at
    required    integer    body    start time (Unix timestamp, milliseconds)
```

## Examples

1. Run `hcloud DAS ShowSingleMetric --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowSingleMetric --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "end_at": 1,
    "instance_infos": [
      {
        "datastore_type": "value",
        "node_infos": [
          {
            "instance_id": "value",
            "node_ids": [
              {}
            ]
          }
        ]
      }
    ],
    "metric_name": "value",
    "start_at": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ShowSingleMetric --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  metric_name
    string    metric name
  unit
    string    unit
  metrics.[N].instance_id
    string    Instance ID
  metrics.[N].node_id
    string    Node ID
  metrics.[N].series.[N]
    array<number>    metric value
  metrics.[N].timestamps.[N]
    array<integer>    timestamp
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "metric_name": "string",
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
  ],
  "unit": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
