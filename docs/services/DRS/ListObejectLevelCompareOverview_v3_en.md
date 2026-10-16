# ListObejectLevelCompareOverview

This API is used to query the overview of an object comparison task.

- Service: DRS (DRS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/jobs/{{job_id}}/object/compare`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
```

## Examples

```bash
hcloud DRS ListObejectLevelCompareOverview/v3 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  create_time
    string    Time when a comparison task is created. The value is a UTC time, for example, 2024-04-09T07:00:57Z.
  start_time
    string    Time when a comparison task starts. The value is a UTC time, for example, 2024-04-09T07:00:57Z.
  status
    string    Status of a comparison task.
    The value can be one of the following:
    - **RUNNING**: The task is being executed.
    - **WAITING_FOR_RUNNING**: The task is waiting to be started.
    - **SUCCESSFUL**: The task is complete.
    - **FAILED**: The task failed.
    - **CANCELLED**: The task is canceled.
    - **TIMEOUT_INTERRUPT**: The task timed out.
    - **FULL_DOING**: The full verification is in progress.
    - **INCRE_DOING**: The incremental verification in progress.
  export_status
    string    Status of generating a comparison result file. The values are as follows:
    - INIT: initial state.
    - EXPORTING: indicates that the comparison result is being exported.
    - EXPORT_COMPLETE: indicates that the comparison result is exported.
    - EXPORT_COMMON_FAILED: indicates that the comparison result fails to be exported.
  report_remain_seconds
    integer    Remaining validity period of a comparison result file, in seconds. If the report is not generated, **-1** is returned.
  compare_job_id
    string    ID of a comparison task.
  error_msg
    string    Failure cause.
  compare_result.[N].type
    string    Object type.
    The value can be one of the following:
    - **DB**: database.
    - **TABLE**: table.
    - **VIEW**: view.
    - **EVENT**: event.
    - **ROUTINE**: stored procedure and function.
    **INDEX**: index.
    **TRIGGER**: trigger.
    - **SYNONYM**: synonym.
    - **FUNCTION**: function.
    - **PROCEDURE**: stored procedure.
    - **TYPE**: user-defined type.
    - **RULE**: rule.
    - **DEFAULT_TYPE**: default value.
    - **PLAN_GUIDE**: execution plan.
    - **CONSTRAINT**: constraint.
    - **FILE_GROUP**: file group.
    - **PARTITION_FUNCTION**: partition function.
    - **PARTITION_SCHEME**: partition scheme.
    - **TABLE_COLLATION**: table collation.
    - **EXTENSIONS**: extension.
  compare_result.[N].source_count
    integer    Number of objects of this type in the source database.
  compare_result.[N].target_count
    integer    Number of objects of this type in the destination database.
  compare_result.[N].status
    integer    Comparison result. The value **0** indicates that the result is inconsistent, the value **2** indicates that the result is consistent, and the value **3** indicates the comparison is incomplete.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "compare_job_id": "bfcdc4d9-f0ae-4108-be42-6974d60cd1d2",
  "compare_result": [
    {
      "source_count": 2,
      "status": 2,
      "target_count": 2,
      "type": "DB"
    },
    {
      "source_count": 2,
      "status": 2,
      "target_count": 2,
      "type": "TABLE"
    },
    {
      "source_count": 2,
      "status": 2,
      "target_count": 2,
      "type": "INDEX"
    },
    {
      "source_count": 2,
      "status": 2,
      "target_count": 2,
      "type": "TABLE_COLLATION"
    }
  ],
  "create_time": "2024-04-02T06:17:56Z",
  "export_status": "INIT",
  "report_remain_seconds": -1,
  "start_time": "2024-04-02T06:17:49Z",
  "status": "SUCCESSFUL"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Task not found. Check the task ID."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
