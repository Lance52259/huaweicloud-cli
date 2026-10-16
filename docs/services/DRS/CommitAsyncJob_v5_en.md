# CommitAsyncJob

This API is used to submit the tasks created asynchronously in batches. After tasks are asynchronously created in batches or parameters are updated, the system automatically verifies the parameters. After the parameters of all tasks are verified and no error is reported, you can call this API to create DRS instances.

- Service: DRS (DRS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/batch-async-jobs/{{async_job_id}}/commit`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --async_job_id
    required    string    path    ID of the tasks created asynchronously in batches, which is returned by the API for asynchronously creating tasks in batches.
```

## Examples

```bash
hcloud DRS CommitAsyncJob/v5 --cli-profile=profileName --project_id=value --async_job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job.async_job_id
    string    ID of tasks asynchronously created in batches.
  job.status
    string    Status of tasks asynchronously created in batches.
  job.msg
    string    Response body for submitting tasks asynchronously created in batches with a specified ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job": {
    "async_job_id": "bd4193aa-072d-4ce6-beec-adffc7252341"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
