# CreateRetryTranscodeTask



- Service: MPC (MPC)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/transcodings/task`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --create_time
    optional    string    body    -
  --end_time
    optional    string    body    -
  --task_id
    optional    string    body    -
  --task_type
    optional    string    body    -
  --tenant_id
    optional    string    body    -
  --use_new_backend
    optional    boolean    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC CreateRetryTranscodeTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC CreateRetryTranscodeTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "create_time": "string",
    "end_time": "string",
    "task_id": "string",
    "task_type": "animate",
    "tenant_id": "string",
    "use_new_backend": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MPC CreateRetryTranscodeTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
