# PatchServiceV2

This API is used to update the service through the patch operation. For details about the patch format, see **json patch**.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `PATCH /v1/{{project_id}}/services/{{service_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-ModelArts-User-ID
    optional    string    header    User ID required for using the agency token to verify the workspace
  --service_id
    required    string    path    Service ID
  --[N].op
    optional    string    body    Operation type. Currently, only replace is supported, indicating the value replacement operation.
  --[N].path
    optional    string    body    Operation path, which complies with the standard JSON PATCH format. It indicates the target path (JSON PATH) of the value to be replaced based on the JSON response body of the service details. Currently, only model-related parameters can be replaced and updated. Therefore, the prefix is fixed to /config/. For example, if you want to update the number of instances in the first model, the path is /config/0/instance_count.
  --[N].value
    optional    string    body    Target value for replacement.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts PatchServiceV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts PatchServiceV2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "op": "string",
    "path": "string",
    "value": "string"
  },
  "path": {
    "project_id": "value",
    "service_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts PatchServiceV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  update_time
    string    Update time. This parameter is returned only when the service configuration upgrade is triggered. For example, if the **config** parameter is modified, the update result can be filtered from the service update records based on this time. This parameter is not returned when the description is modified or the service is started or stopped.
  resource_ids
    string    Updated resource IDs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resource_ids": [
    "INF-ae2aa85ce2a3fcac-1700530937033",
    "INF-ae2aa85ca9542b46-1700530937026"
  ],
  "update_time": 1700625410586
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
