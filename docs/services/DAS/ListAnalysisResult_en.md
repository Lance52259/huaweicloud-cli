# ListAnalysisResult

get analysis results

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/query-analysis-result`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListAnalysisResult --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListAnalysisResult --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "slowSqlAnalysis",
    "datastore_type": "MySQL",
    "end_time": 1729103093329,
    "metrics": [
      {}
    ],
    "node_id": "string",
    "start_time": 1728103093329
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListAnalysisResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
