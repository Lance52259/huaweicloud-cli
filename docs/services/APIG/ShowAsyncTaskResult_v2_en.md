# ShowAsyncTaskResult

This API is used to query the result of an asynchronous task.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/async-tasks/{{task_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --task_id
    required    string    path    Asynchronous task ID.
```

## Examples

```bash
hcloud APIG ShowAsyncTaskResult/v2 --cli-profile=profileName --project_id=value --instance_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Task ID.
  task_result
    string    Task result. A string can be converted into a JSON object.
    If task_type is set to import_api, the fields include group_id, success (array), failure (array), swagger (structure), and ignore (array).
      - success (array): contains four fields: id (ID of a successfully imported API), method (API request method), path (API request path), and action (update or create).
      - failure (array): contains four fields: method (API request method), path (API request path), error_code (import error code), and error_msg (import error message).
      - swagger (structure): contains two fields: id (swagger file ID) and result (import result).
      - ignore (array): contains two elements: method (API request method) and path (API request path).
    If task_type is set to export_api, the fields include file_type and content.
  task_status
    string    Asynchronous task status.
    - waiting: The asynchronous task is waiting to be processed.
    - processing: The asynchronous task is being processed.
    - succeeded: The asynchronous task is complete.
    - failed: The asynchronous task failed.
  task_type
    string    Task type. Options: import_api and export_api. Both types of tasks are asynchronous.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "d9ce8c9eede54b3f841ec324fe0bfdc2",
  "task_result": "{\"success\":[{\"id\":\"ee93ce6815f04896b301452982b92222\",\"action\":\"create\",\"method\":\"GET\",\"path\":\"/test1\"}],\"failure\":[],\"swagger\":{\"id\":\"de1852ab6c5e4090b0bd88a02058e650\",\"result\":\"Success\"},\"group_id\":\"9100ae30705947cc9543d37cd7fb388c\"}",
  "task_status": "succeed",
  "task_type": "import_api"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2001",
  "error_msg": "The request parameters must be specified,parameterName:task_id. Please refer to the support documentation"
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
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIG.3093",
  "error_msg": "The asynchronous task d9ce8c9eede54b3f841ec324fe0bfdc2 does not exist"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
