# BatchStopJobsAction

This API is used to batch stop tasks with a specified ID.

- Service: DRS (DRS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/jobs/batch-stop`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --jobs.[N].job_id
    required    string    body    Task ID.
  --jobs.[N].is_force_stop
    optional    boolean    body    If a task is forcibly stopped, the value is **true**. The default value is **false**.
```

## Examples

```bash
hcloud DRS BatchStopJobsAction/v5 --cli-profile=profileName --project_id=value --jobs.[N].job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  jobs.[N]
    array<string>    Response body for operating a task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
    {
      "id": "c7debc9c-8e09-4a5d-8dd6-cc44f78jb20r",
      "name": "DRS-1234",
      "status": "Success"
    },
    {
      "error_code": "DRS.10020102",
      "error_msg": "Job does not exist, please check job ID",
      "id": "dc6016cf-f3b6-4c2d-b4d7-5084b0fjb20r",
      "name": "DRS-2345",
      "status": "Failed"
    }
  ]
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
