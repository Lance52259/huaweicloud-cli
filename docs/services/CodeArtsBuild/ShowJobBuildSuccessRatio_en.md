# ShowJobBuildSuccessRatio

Querying the Build Success Rate

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/report/ratio`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --interval
    required    integer    query    The query's time range, which can be set to the last few days.
  --job_id
    required    string    query    Build task ID.
    It is a 32-character string that includes digits and letters. It can be found at the end of the browser URL when the build task is edited.
  --repository_name
    required    string    query    Code repository name.
  --branch
    optional    string    query    Code repository branch name.
```

## Examples

1. Run `hcloud CodeArtsBuild ShowJobBuildSuccessRatio --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsBuild ShowJobBuildSuccessRatio --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "branch": "value",
    "interval": 1,
    "job_id": "value",
    "repository_name": "value"
  }
}
```

```bash
hcloud CodeArtsBuild ShowJobBuildSuccessRatio --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.job_id
    string    Task ID.
  result.branch
    string    Branch.
  result.total_success_count
    integer    Total number of successful builds.
  result.total_count
    integer    Total number of builds.
  result.total_success_ratio_fraction
    string    Total success rate.
  result.every_day_report.[N].date
    string    Date.
  result.every_day_report.[N].success_ratio
    integer    Success rate.
  status
    string    Returned status information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "branch": "all",
    "every_day_report": [
      "string"
    ],
    "job_id": "901878212b1a49be9c1a1054c272762a",
    "total_count": 1,
    "total_success_count": 1,
    "total_success_ratio_fraction": "2/3"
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
