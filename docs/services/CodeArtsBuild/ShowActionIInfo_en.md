# ShowActionIInfo

This API is used to obtain build logs after task execution.

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/log/stage/page`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --build_no
    required    integer    query    Build number of the task. It starts at 1 and increments by 1 each time the build task runs.
  --end_offset
    required    integer    query    **Definition**:
    Where the query ends.
    **Constraints**:
    N/A.
    **Range**:
    Use only numbers that are 0 or greater.
  --job_id
    required    string    query    Build task ID.
    It is a 32-character string that includes digits and letters. It can be found at the end of the browser URL when the build task is edited.
  --start_offset
    required    integer    query    **Definition**:
    Where the query begins.
    **Constraints**:
    N/A.
    **Range**:
    Use only numbers that are 0 or greater.
  --sort
    optional    string    query    **Definition**:
    Sorting order.
    **Constraints**:
    N/A.
    **Range**:
    AES or DESC.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsBuild ShowActionIInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsBuild ShowActionIInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "build_no": 1,
    "end_offset": 1,
    "job_id": "value",
    "sort": "value",
    "start_offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsBuild ShowActionIInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.has_more
    boolean    **Definition**:
    Whether there are remaining logs.
    **Constraints**:
    N/A.
    **Range**:
    true or false
    **Default Value**:
    N/A.
  result.start_offset
    string    **Definition**:
    The offset used to specify a starting point in the result set returned by a query.
    **Constraints**:
    N/A.
    **Range**:
    The value consists of numbers.
    **Default Value**:
    N/A.
  result.end_offset
    string    **Definition**:
    The offset used to specify an end point in the result set returned by a query.
    **Constraints**:
    N/A.
    **Range**:
    The value consists of numbers.
    **Default Value**:
    N/A.
  result.log
    string    **Definition**:
    Returned log content. Request again if it is empty.
    **Constraints**:
    N/A.
    **Range**:
    N/A.
    **Default Value**:
    N/A.
  result.location
    string    **Definition**:
    Log source.
    **Constraints**:
    N/A.
    **Range**:
    N/A.
    **Default Value**:
    N/A.
  error
    string    Returned error message.
  status
    string    Returned status information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": {
    "end_offset": 24351,
    "has_more": false,
    "location": "jenkins",
    "log": "[2025/06/26 14:23:32.169 GMT+08:00] [INFO] [codeCheckOut:external_pre_checkout] : ThisStepBeginsToExecute\n[2025/06/26 14:23:32.172 GMT+08:00]...",
    "start_offset": 0
  },
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
