# ShowInstanceMetric

Show instance metric

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instance/query-instance-metric`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ShowInstanceMetric --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowInstanceMetric --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "engine_type": "mysql",
    "infos": [
      {
        "instance_id": "12345"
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ShowInstanceMetric --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
