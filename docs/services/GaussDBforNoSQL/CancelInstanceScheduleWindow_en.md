# CancelInstanceScheduleWindow

This function is used to cancel a scheduled task based on the task ID.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/scheduled-jobs/{{job_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    Task ID. The value is the same as the job_id field returned in the scheduled task list.
```

## Examples

```bash
hcloud GaussDBforNoSQL CancelInstanceScheduleWindow --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
