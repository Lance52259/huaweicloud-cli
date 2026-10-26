# ShowRiskTrend

query risk trend

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/tenant-panel/query-risk-trend`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ShowRiskTrend --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowRiskTrend --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ShowRiskTrend --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
