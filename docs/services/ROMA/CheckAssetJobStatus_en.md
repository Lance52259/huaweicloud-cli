# CheckAssetJobStatus

This API is used to query the job progress.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/assets/jobs/{{job_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --job_id
    required    string    path    Job ID.
```

## Examples

```bash
hcloud ROMA CheckAssetJobStatus --cli-profile=profileName --project_id=value --instance_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  archive_id
    string    ID of the asset package to download when the job is exported.
  begin_time
    number    Start time of the job.
  end_time
    number    End time of the job.
  id
    string    Job ID.
  progress_percent
    number    Job progress percentage.
  reasons.[N].error_code
    string    Error code.
  reasons.[N].error_msg
    string    Error message.
  reasons.[N].resource_name
    string    Resource name.
  reasons.[N].resource_type
    string    Resource type.
  status
    string    Job status.
     - **Running**: The job is being executed.
     - **Success**: The job is successfully executed. For an export job, you can use archive_id to download the asset package.
     - **Failed**: The job fails to be executed. You can view the cause of the error in the **reason** field.
     - **Finished**: The job is completed. For an export job, if the asset package is downloaded within the validity period, the job status changes from **Success** to **Finished**. In this case, the **archive_id** field is not returned.
  type
    string    Job type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "archive_id": "string",
  "begin_time": "2019-12-06T06:49:04Z",
  "end_time": "2019-12-06T06:50:04Z",
  "id": "ff8080814dbd65d7014dbe0d84db0013",
  "progress_percent": 0.35,
  "reason": [
    {
      "error_code": "ROMA.00000101",
      "error_msg": "some error details here",
      "resource_name": "myApp",
      "resource_type": "application"
    }
  ],
  "status": "Running",
  "type": "exportAsset"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "ROMA.00000101",
  "error_details": "some error details here",
  "error_msg": "error summary",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
