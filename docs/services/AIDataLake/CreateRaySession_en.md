# CreateRaySession

Create an interactive session. This API is synchronous, used for interactive tools like Notebook to connect to Ray clusters. In federation user authentication scenarios, returns the credential name corresponding to the federation user identity.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/workspaces/{{workspace_id}}/ray-sessions`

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
  --endpoint_name
    required    string    body    **Parameter Description**: Endpoint name。
    **Constraints**: Follows RFC 1035 specification, starts with a letter, ends with a letter or number。
    **Value Range**: Length is 1-63 characters, contains lowercase letters, numbers, and hyphens.
    **Default Value**: N/A.
  --name
    required    string    body    **Parameter Description**: Session name。
    **Constraints**: N/A.
    **Value Range**: Length is 1-47 characters, combination of Chinese characters, letters, numbers, hyphens, periods, and spaces。
    **Default Value**: N/A.
  --name
    required    string    body    **Parameter Description**: JobName.
    **Constraints**: N/A.
    **Value Range**: Length is 1-47 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --description
    optional    string    body    **Parameter Description**: Description information。
    **Constraints**: N/A.
    **Value Range**: 0-1024 characters。
    **Default Value**: N/A.
  --description
    optional    string    body    **Parameter Description**: Description information.
    **Constraints**: N/A.
    **Value Range**: 0~1024。
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake CreateRaySession --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake CreateRaySession --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": {},
    "endpoint_name": "string",
    "name": {}
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake CreateRaySession --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  session_id
    string    **Parameter Description**: Session ID。
    **Value Range**: Length is 1-36 characters, combination of English letters, numbers and hyphens。
  secret_name
    string    **Parameter Description**: Pod-agency Secret name, used for mounting federation identity credentials. Returns empty string in non-AIHub federation authentication scenarios.
    **Constraints**: N/A.
    **Value Range**: Length does not exceed 256 characters, returns empty string when empty.
    **Default Value**: Empty string。
  ray_grpc_server_port
    string    **Parameter Description**: Ray cluster GRPC connection port number。
    **Constraints**: N/A.
    **Value Range**: Length does not exceed 5 characters, returns empty string when empty。
    **Default Value**: Empty string。
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ray_grpc_server_port": "10001",
  "secret_name": "pod_agency_myAgency_001234_20260717120000",
  "session_id": "ac8111bf-3601-4905-8ddd-b41d3e636a4e"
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
