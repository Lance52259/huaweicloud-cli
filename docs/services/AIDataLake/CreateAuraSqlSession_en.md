# CreateAuraSqlSession

Create SQL Session。
Users create through this API on the specified endpoint SQL Session, by inputting endpoint ID and LakeFormation configuration, returns session information.
This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/workspaces/{{workspace_id}}/aura-sessions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --catalog_context.catalog_name
    required    string    body    **Parameter Description**: LakeFormation catalog name.
    **Constraints**: N/A.
    **Value Range**: Length is 1-255 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --endpoint_name
    required    string    body    **Parameter Description**: EndpointName.
    **Constraints**: N/A.
    **Value Range**: Length is 1-128 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --wait_timeout
    optional    integer    body    **Parameter Description**: Session creation queue wait time, unit: seconds.
    **Constraints**: N/A.
    **Value Range**: 300~7200。
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake CreateAuraSqlSession --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake CreateAuraSqlSession --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "catalog_context": {
      "catalog_name": "string"
    },
    "endpoint_name": "endpoint1",
    "wait_timeout": 0
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake CreateAuraSqlSession --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  session_id
    string    **Parameter Description**: Session ID.
    **Value Range**: Length is 1-32 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
  status
    string    **Parameter Description**: Session status.
    **Value Range**: 
      - RUNNING: Running.
      - CLOSED: Closed.
      - WAITING: Waiting.
      - CREATING: Creating.
      - FAIL: Failure.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "session_id": "ac8111bf-3601-4905-8ddd-b41d3e636a4e",
  "status": "RUNNING"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIDataLake.00092031",
  "error_msg": "Invalid parameter name",
  "solution_msg": "Please enter parameters in the correct format."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "AIDataLake.00090030",
  "error_msg": "Unauthorized requests.",
  "solution_msg": "Check permissions and retry after authorization."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "AIDataLake.00090009",
  "error_msg": "The resource not exists.",
  "solution_msg": "Please try to use correct info."
}
```
### Error response example (HTTP 408)

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
