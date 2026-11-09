# ShowTaskLogs

Querying the execution logs of a deployment record.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v1/applications/{{app_id}}/records/{{record_id}}/logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --app_id
    required    string    path    Application ID
  --record_id
    required    string    path    Deployment record ID
  --end_offset
    required    string    query    End position, starts at 0; length 1-19
  --offset
    required    string    query    Start position, default 0; length 1-19
  --step_id
    optional    string    query    Step ID; if provided, logs are queried by step; length 1-60
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsDeploy ShowTaskLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy ShowTaskLogs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "app_id": "value",
    "record_id": "value"
  },
  "query": {
    "end_offset": "value",
    "offset": "value",
    "step_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsDeploy ShowTaskLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.has_more
    boolean    Whether there are more log entries
  result.text
    string    Log content
  result.offset
    string    Log start offset
  result.end_offset
    string    Log end offset, used with the offset parameter
  status
    string    Query deployment log status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "end_offset": 36280,
      "has_more": false,
      "offset": 21594,
      "text": "[2023/10/29 14:42:37.380 GMT+08:00] [INFO]..."
    }
  ],
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
