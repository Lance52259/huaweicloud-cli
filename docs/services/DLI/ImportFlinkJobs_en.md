# ImportFlinkJobs

This API is used to import a Flink job with a POST request. The request body is in JSON format.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/streaming/jobs/import`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --zip_file
    required    string    body    Path of the ZIP file imported to OBS. You can enter a directory to import all ZIP files in the directory.
  --is_cover
    optional    boolean    body    Whether to overwrite an existing job if the name of the imported job is the same as the existing job name.
```

## Examples

```bash
hcloud DLI ImportFlinkJobs --cli-profile=profileName --project_id=value --zip_file=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    string    Whether the request is executed. Value **true** indicates that the request is successfully executed.
  job_mapping.[N].new_job_id
    integer    Job ID after the import is complete. If **is_cover** is set to false and a job with the same name already exists, value **-1** is returned.
  job_mapping.[N].old_job_id
    integer    Job ID in the imported file.
  job_mapping.[N].remark
    string    Remarks about the imported job.
  message
    string    Message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "jobs_mapping": [
    {
      "new_job_id": "200",
      "old_job_id": "100",
      "remark": "Job successfully created"
    }
  ],
  "message": "Job imported."
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.29002",
  "error_msg": "zip file path error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
