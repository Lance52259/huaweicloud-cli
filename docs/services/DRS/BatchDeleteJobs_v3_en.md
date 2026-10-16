# BatchDeleteJobs

This API is used to stop tasks in batches or delete real-time migration, real-time synchronization, and real-time DR tasks.

- Service: DRS (DRS)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/jobs/batch-jobs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --jobs.[N].delete_type
    required    string    body    terminate indicates that the migration task is stopped, force_terminate indicates that the migration task is forcibly stopped, and delete indicates that the migration task is deleted.
  --jobs.[N].job_id
    required    string    body    Task ID.
  --jobs.[N].is_show_breakpoint_position
    optional    boolean    body    Specifies whether to display breakpoint information when a MySQL migration, synchronization, data subscription, or real-time DR task is complete.
```

## Examples

1. Run `hcloud DRS BatchDeleteJobs/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS BatchDeleteJobs/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "jobs": [
      {
        "delete_type": "value",
        "is_show_breakpoint_position": true,
        "job_id": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS BatchDeleteJobs/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  results.[N].id
    string    Task ID.
  results.[N].status
    string    Status.
  results.[N].error_code
    string    Error code.
  results.[N].error_msg
    string    Error message.
  count
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "count": 2,
  "results": [
    {
      "id": "4c6ac8c0-2f51-426a-97b2-cb2c668jb201",
      "status": "success"
    },
    {
      "error_code": "DRS.M01504",
      "error_msg": "Another operation is being performed on the migration task or the migration task is abnormal. Try again later.",
      "id": "6211d20d-0006-41da-836e-db3301ajb20b",
      "status": "failed"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
