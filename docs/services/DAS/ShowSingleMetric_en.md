# ShowSingleMetric

Query Single Metric New

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/tenant-panel/multi-nodes/single-metric`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ShowSingleMetric --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowSingleMetric --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_at": 1736403967049,
    "instance_infos": [
      {
        "datastore_type": "MySQL",
        "node_infos": [
          {
            "instance_id": "5c59fa7d6f09456b947f32922f9aeda1in01",
            "node_ids": [
              {}
            ]
          }
        ]
      }
    ],
    "metric_name": "mem_usage",
    "start_at": 1736402167049
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ShowSingleMetric --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
