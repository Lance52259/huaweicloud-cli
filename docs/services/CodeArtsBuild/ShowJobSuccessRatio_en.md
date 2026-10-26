# ShowJobSuccessRatio

Check the build task build success rate based on the start time and end time.

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v3/jobs/{{job_id}}/success-ratio`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --job_id
    required    string    path    ID of the created task [Obtaining the build task list of the project] (https://support.huaweicloud.com/api-codeci/ShowJobListByProjectId.html);
    A 32-digit string of digits and letters at the end of the browser URL when you edit the build task.
  --end_time
    required    string    query    End time of a range. The format is yyyy-MM-dd.
  --start_time
    required    string    query    Start time of a range. The format is yyyy-MM-dd.
```

## Examples

```bash
hcloud CodeArtsBuild ShowJobSuccessRatio --cli-profile=profileName --job_id=value --end_time=value --start_time=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  success_count
    integer    Number of successful task creation times
  total_count
    integer    Total number of task build times
  success_ratio
    number    Task success rate, which is accurate to two decimal places.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "success_count": 2,
  "success_ratio": 0.67,
  "total_count": 3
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
