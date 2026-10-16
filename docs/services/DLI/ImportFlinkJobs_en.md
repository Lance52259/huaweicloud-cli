# ImportFlinkJobs

This API is used to import a Flink job with a POST request. The request body is in JSON format.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/streaming/jobs/import`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
