# ShowWorkFlowMetric

This API is used to query the metrics of a function flow.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/workflow-statistic/{{workflow_urn}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workflow_urn
    required    string    path    Flow URN. Format:urn:fss:<region_id>:<project_id>:workflow:\<package\>:<workflow_name>:\<version\>Currently, package and version can only be set to default and latest, respectively.
  --end_time
    optional    string    query    Timestamp of the end time, precise to milliseconds.
  --period
    optional    string    query    Time period, in minutes.
  --start_time
    optional    string    query    Timestamp of the start time, precise to milliseconds.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud FunctionGraph ShowWorkFlowMetric --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph ShowWorkFlowMetric --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "workflow_urn": "value"
  },
  "query": {
    "end_time": "value",
    "period": "value",
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud FunctionGraph ShowWorkFlowMetric --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count.[N].timestamp
    integer    Timestamp.
  count.[N].value
    number    Value.
  duration.[N].timestamp
    integer    Timestamp.
  duration.[N].value
    number    Value.
  fail_count.[N].timestamp
    integer    Timestamp.
  fail_count.[N].value
    number    Value.
  running_count.[N].timestamp
    integer    Timestamp.
  running_count.[N].value
    number    Value.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
