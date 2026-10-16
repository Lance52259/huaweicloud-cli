# ShowReportSummary

Obtaining the Coverage

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/report/{{job_id}}/summary`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --job_id
    required    string    path    ID of the created task [Obtaining the build task list of the project] (https://support.huaweicloud.com/api-codeci/ShowJobListByProjectId.html);
    A 32-digit string of digits and letters at the end of the browser URL when you edit the build task.
  --build_no
    required    integer    query    Build number of the task. It starts at 1 and increments by 1 each time the build task runs.
```

## Examples

```bash
hcloud CodeArtsBuild ShowReportSummary --cli-profile=profileName --job_id=value --build_no=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Status.
  error
    object    Error.
  result.summary.job_id
    string    Task ID.
  result.summary.build_no
    integer    Build No.
  result.summary.stage_name
    string    The action name, such as stage2, which corresponds to the build action.
  result.summary.root_id
    string    Report ID.Report ID.
  result.summary.total
    integer    Total number.
  result.summary.success
    integer    Success count.
  result.summary.failures
    integer    Failure count.
  result.summary.errors
    integer    Number of errors.
  result.summary.others
    integer    Others.
  result.summary.success_density
        Build duration.
  result.summary.execution_time
    integer    Execution duration.
  result.summary.genrate_time
    string    Generation time.
  result.summary.region
    string    Region.
  result.summary.is_success
    boolean    Passed or not.
  result.sub_summarys.[N].job_id
    string    Task ID.
  result.sub_summarys.[N].build_no
    integer    Build No.
  result.sub_summarys.[N].stage_name
    string    The action name, such as stage2, which corresponds to the build action.
  result.sub_summarys.[N].root_id
    string    Report ID.Report ID.
  result.sub_summarys.[N].total
    integer    Total number.
  result.sub_summarys.[N].success
    integer    Success count.
  result.sub_summarys.[N].failures
    integer    Failure count.
  result.sub_summarys.[N].errors
    integer    Number of errors.
  result.sub_summarys.[N].others
    integer    Others.
  result.sub_summarys.[N].success_density
        Build duration.
  result.sub_summarys.[N].execution_time
    integer    Execution duration.
  result.sub_summarys.[N].genrate_time
    string    Generation time.
  result.sub_summarys.[N].region
    string    Region.
  result.sub_summarys.[N].is_success
    boolean    Passed or not.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": {
    "sub_summarys": [
      {
        "build_no": 1,
        "errors": 0,
        "execution_time": 8602,
        "failures": 0,
        "genrate_time": "2024-09-20T06:41:03.000+00:00",
        "is_success": true,
        "job_id": "c798139500d2456d82d95d108f182b5a",
        "others": 0,
        "region": "cn-north-7",
        "root_id": "e3dc82de-597b-46e4-98e7-7b55652184de",
        "stage_name": "stage3",
        "success": 1,
        "success_density": 1,
        "total": 1
      }
    ],
    "summary": {
      "build_no": 1,
      "errors": 0,
      "execution_time": 8602,
      "failures": 0,
      "genrate_time": "2024-09-20T06:41:03.000+00:00",
      "is_success": true,
      "job_id": "c798139500d2456d82d95d108f182b5a",
      "others": 0,
      "region": "cn-north-7",
      "root_id": "025fa618-a241-4219-87b5-e0e2b0ce0c89",
      "stage_name": "stage3",
      "success": 1,
      "success_density": 1,
      "total": 1
    }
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
