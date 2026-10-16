# ShowResourcesJobDetail

Interface for Querying Job Status

- Service: EIP (EIP)
- API Version: v2
- Request: `GET /v1/{{project_id}}/jobs/{{job_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    Job ID returned by the batch operation.
```

## Examples

```bash
hcloud EIP ShowResourcesJobDetail/v2 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Job id
  job_type
    string    Job type
  begin_time
    string    Creation time
  end_time
    string    Creation completion time
  status
    string    Job status
  error_code
    string    Error Code
  fail_reason
    string    Error information
  entities.sub_jobs.[N]
    array<object>    Subjob information. The type is the same as that of the primary job.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "begin_time": "2022-12-05T08:10:19.951Z",
  "end_time": "2022-12-05T08:10:21.864Z",
  "entities": {
    "sub_jobs": []
  },
  "error_code": null,
  "fail_reason": null,
  "job_id": "ff808082843684110184e155fdb36461",
  "job_type": "createBatchPublicip",
  "status": "SUCCESS"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
