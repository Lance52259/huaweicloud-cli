# ListActiveAsyncInvocations

This API is used to query active asynchronous invocation requests.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/functions/{{function_urn}}/active-async-invocations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --function_urn
    required    string    path    Function URN. For details, see the function model description.
  --limit
    optional    string    query    Maximum number of data records returned in a request. Max.: 500. Default: 100.
  --marker
    optional    string    query    Start position of the current query. The default value is 0.
  --query_begin_time
    optional    string    query    Start time of the query. The format is "YYYY-MM-DD'T'HH:mm:ss" (UTC time). If this parameter is not specified, the time starts from the last hour by default.
  --query_end_time
    optional    string    query    End time of the query. The format is "YYYY-MM-DD'T'HH:mm:ss" (UTC time). If this parameter is not specified, the end time is the current time by default.
  --requests
    optional    string    query    Asynchronous request ID. Separate multiple IDs with commas (,). Max. 10 request IDs. If this parameter is not specified, all asynchronous invocation requests are queried by default.
  --status
    optional    string    query    Status of asynchronous invocation records to query. If this parameter is not specified, the invocation records of all statuses are queried. Options:
    WAIT
    RUNNING
    SUCCESS
    FAIL
    DISCARD
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud FunctionGraph ListActiveAsyncInvocations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph ListActiveAsyncInvocations --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "function_urn": "value",
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "marker": "value",
    "query_begin_time": "value",
    "query_end_time": "value",
    "requests": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud FunctionGraph ListActiveAsyncInvocations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  invocations.[N].request_id
    string    Asynchronous invocation request ID.
  invocations.[N].status
    string    Asynchronous invocation status. Options:
    - WAIT
    - RUNNING
    - SUCCESS
    - FAIL
    - DISCARD
  invocations.[N].error_message
    string    Asynchronous invocation error information. If the execution is successful, no value is returned.
  invocations.[N].error_code
    integer    Asynchronous invocation error code. If the execution is successful, 0 is returned.
  invocations.[N].start_time
    string    Start time of the asynchronous invocation. The format is "YYYY-MM-DD'T'HH:mm:ss" (UTC time).
  invocations.[N].end_time
    string    End time of the asynchronous invocation. The format is "YYYY-MM-DD'T'HH:mm:ss" (UTC time).
  count
    integer    Total number of queried data records.
  next_marker
    integer    Start position for querying records on the next page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 10,
  "invocations": [
    {
      "end_time": "2019-10-25T15:37:27",
      "error_code": 0,
      "error_message": "",
      "request_id": "403fcbd6-ec41-401f-9fa7-386f3d3d****",
      "start_time": "2019-10-25T15:37:27",
      "status": "SUCCESS"
    }
  ],
  "next_marker": 1
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "FSS.0403",
  "error_msg": "invalid token"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "FSS.0404",
  "error_msg": "can not find function"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "FSS.0500",
  "error_msg": "xxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
