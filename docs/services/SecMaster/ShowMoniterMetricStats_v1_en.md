# ShowMoniterMetricStats

This API is used to obtain metric statistics.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/moniter/metric/statistics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --dataspace_id
    required    string    body    Data space ID.
  --end_timestamp
    required    integer    body    End time.
  --pipe_id
    required    string    body    Data pipeline ID.
  --start_timestamp
    required    integer    body    Start time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ShowMoniterMetricStats/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ShowMoniterMetricStats/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dataspace_id": "string",
    "end_timestamp": 0,
    "pipe_id": "string",
    "start_timestamp": 0
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ShowMoniterMetricStats/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.[N].average_msg_bytes
    number    Average consumption size.
  result.[N].subscribe_msgs
    integer    Number of consumption records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "average_msg_bytes": 4588.3,
      "subscribe_msgs": 591492
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
