# DebugApi

Debug the API.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/service/apis/{{api_id}}/instances/{{instance_id}}/test`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --Dlm-Type
    optional    string    header    Specifies the version type of the data service. The value can be SHARED or EXCLUSIVE.
  --api_id
    required    string    path    API ID.
  --instance_id
    required    string    path    Cluster ID.
  --body
    optional    string    body    Request body
  --paras.page_num
    optional    string    body    page num
  --paras.page_size
    optional    string    body    page size
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio DebugApi --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio DebugApi --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "body": "value",
    "paras": {
      "page_num": "value",
      "page_size": "value"
    }
  },
  "path": {
    "api_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio DebugApi --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request No.
  url
    string    Request URL
  result
    string    Debugging result
  timeout
    integer    Debugging duration
  success
    boolean    Whether the debugging is successful
  request_header.path
    string    Request path
  request_header.user_agent
    string    Agent (fixed value)
  request_header.x_apig_mode
    string    Request mode (fixed value)
  request_header.x_app_identity
    integer    Identification No. (fixed value)
  response_header.result_status
    string    Whether the request is successful
  response_header.content_length
    integer    Content length
  response_header.connection
    string    Connection status
  response_header.cache_control
    string    Cache control (fixed value)
  response_header.content_type
    string    Content type (fixed value)
  response_header.date
    string    Date
  response_header.x_request_id
    string    Request ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_header": {
    "path": "GET /testApi/1 HTTP",
    "user_agent": "DLMDebugClient/1.0",
    "x_apig_mode": "DEBUG",
    "x_app_identity": 1
  },
  "request_id": "704742365000242752",
  "response_header": {
    "cache_control": "private",
    "connection": "keep-alive",
    "content_length": 2,
    "content_type": "application/json;charset=UTF-8",
    "date": "Tue Apr 28 17:14:37 GMT+08:00 2020",
    "result_status": "HTTP 200 Success",
    "x_request_id": "704742365000242752"
  },
  "result": "[]",
  "success": true,
  "timeout": 3826,
  "url": "/testApi/1"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
