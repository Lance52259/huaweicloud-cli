# ShowSqlJobProgress

This API is used to obtain the job execution progress. If a job is being executed, information about its subjobs can be obtained. If a job has just started or has ended, information about its subjobs cannot be obtained.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1/{{project_id}}/jobs/{{job_id}}/progress`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    Job ID.
```

## Examples

```bash
hcloud DLI ShowSqlJobProgress --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "job_id": "85798b38-ae44-48eb-bb90-7cf0dcdafe7b",
  "message": "",
  "progress": 0,
  "status": "RUNNING",
  "sub_job_id": 0,
  "sub_jobs": [
    {
      "id": 0,
      "job_group": "85798b38-ae44-48eb-bb90-7cf0dcdafe7b",
      "name": "runJob at FileFormatWriter.scala:266",
      "num_active_stages": 1,
      "num_active_tasks": 1,
      "num_completed_indices": 0,
      "num_completed_stages": 0,
      "num_completed_tasks": 0,
      "num_failed_stages": 0,
      "num_failed_tasks": 0,
      "num_killed_tasks": 0,
      "num_skipped_stages": 0,
      "num_skipped_tasks": 0,
      "num_tasks": 1,
      "stage_ids": [
        0
      ],
      "status": "RUNNING",
      "submission_time": "Mon Jul 27 17:24:03 CST 2020"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.0999",
  "error_msg": "The queue backend version is too old or the queue is busy."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
