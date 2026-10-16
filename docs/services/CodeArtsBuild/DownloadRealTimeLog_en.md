# DownloadRealTimeLog

Download Real Time Log

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v3/jobs/{{job_id}}/{{build_no}}/real-time-log`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --build_no
    required    integer    path    build task build ID, which starts from 1 and increases by 1 for each build.
  --job_id
    required    string    path    ID of the created task [Obtaining the build task list of the project] (https://support.huaweicloud.com/api-codeci/ShowJobListByProjectId.html);
    A 32-digit string of digits and letters at the end of the browser URL when you edit the build task.
  --offset
    required    integer    query    Offset, the offset returned from the previous request
  --length
    optional    integer    query    Can control the length of the returned content, with a default value of 1000000
```

## Examples

1. Run `hcloud CodeArtsBuild DownloadRealTimeLog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsBuild DownloadRealTimeLog --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "build_no": 1,
    "job_id": "value"
  },
  "query": {
    "length": 1,
    "offset": 1
  }
}
```

```bash
hcloud CodeArtsBuild DownloadRealTimeLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.has_more_data
    boolean    Are there any remaining log identifiers
  result.offset
    integer    Offset, can be used for the next request
  result.content
    string    Return log content, may be empty, please request again
  result.current_offset
    integer    Current request offset
  error
    string    error
  status
    string    status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": {
    "content": "[2023/12/21 15:44:18.743 GMT+08:00] [INFO] Building jar: ***//target/server-1.0.jar\\n[2023/12/21 15:44:18.744 GMT+08:00] [INFO] ------------------------------------------------------------------------\\n[2023/12/21 15:44:18.744 GMT+08:00] [INFO] BUILD SUCCESS\\n[2023/12/21 15:44:18.744 GMT+08:00] [INFO] ------------------------------------------------------------------------\\n[2023/12/21 15:44:18.744 GMT+08:00] ",
    "current_offset": 121768,
    "has_more_data": true,
    "offset": 126548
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
