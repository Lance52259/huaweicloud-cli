# ListJunitCoverageSummary

Obtaining Unit Test Coverage Reports

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/report/junit/coverage/list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --build_no
    required    integer    query    Build number of the task. It starts at 1 and increments by 1 each time the build task runs.
  --job_id
    required    string    query    Build task ID.
    It is a 32-character string that includes digits and letters. It can be found at the end of the browser URL when the build task is edited.
```

## Examples

```bash
hcloud CodeArtsBuild ListJunitCoverageSummary --cli-profile=profileName --build_no=1 --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.unit_summary_list.[N].job_id
    string    Task ID.
  result.unit_summary_list.[N].build_no
    integer    Build number of the task. It starts at 1 and increments by 1 each time the build task runs.
  result.unit_summary_list.[N].stage_name
    string    Stage name.
  result.unit_summary_list.[N].root_id
    string    Resource ID, which is used for downloading the coverage report.
  result.unit_summary_list.[N].region
    string    The region where the tenant is located.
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
    "unit_summary_list": [
      {
        "build_no": 1,
        "job_id": "c798139500d2456d82d95d108f182b5a",
        "region": "cn-north-7",
        "root_id": "bc94b6f4-b355-41ca-862a-bfe0e60d4f9f",
        "stage_name": "stage3"
      }
    ]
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
