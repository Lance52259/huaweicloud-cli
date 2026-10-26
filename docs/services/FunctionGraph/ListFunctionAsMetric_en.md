# ListFunctionAsMetric

This API is used to query the top functions for a specified metric.

By default, the top ten functions with the most errors in the last day are queried.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/function/report`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_time
    optional    string    query    End time.
  --limit
    optional    string    query    Metric type. Default value: failcount.
  --start_time
    optional    string    query    Start time.
  --type
    optional    string    query    Metric type. Default value: failcount.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud FunctionGraph ListFunctionAsMetric --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph ListFunctionAsMetric --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": "value",
    "start_time": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud FunctionGraph ListFunctionAsMetric --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  values.[N].key
    string    Function URN.
  values.[N].value
    integer    Metric value.
  next_marker
    integer    Next read location.
  count
    integer    Total number of functions returned.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "next_marker": 2,
  "values": [
    {
      "key": "funcUrn1",
      "value": 1
    },
    {
      "key": "funcUrn2",
      "value": 2
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
