# ShowJob

Queries the execution status of an asynchronous task, such as a desktop creation task.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/workspace-jobs/{{job_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    Task ID.
```

## Examples

```bash
hcloud Workspace ShowJob --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Task ID.
  job_type
    string    Task type.
  begin_time
    string    Task start time.
  end_time
    string    Task end time.
  status
    string    Task status.
  job_error_code
    string    Task error code.
  fail_reason
    string    Task failure cause.
  sub_jobs_total
    integer    Total number of subtasks.
  sub_jobs.[N].id
    string    Subtask ID.
  sub_jobs.[N].job_type
    string    Task type.
  sub_jobs.[N].entities.desktop_id
    string    Desktop ID.
  sub_jobs.[N].entities.product_id
    string    Package ID.
  sub_jobs.[N].entities.user_name
    string    Username.
  sub_jobs.[N].entities.desktop_name
    string    Desktop name.
  sub_jobs.[N].entities.ip_address
    string    IP address.
  sub_jobs.[N].begin_time
    string    Task creation time.
  sub_jobs.[N].end_time
    string    Task end time.
  sub_jobs.[N].status
    string    Task status.
  sub_jobs.[N].error_code
    string    Error code of a failed task.
  sub_jobs.[N].fail_reason
    string    Task failure cause.
  sub_jobs.[N].host
    string    IP address of the server where the task is executed.
  sub_jobs.[N].project_id
    string    Project ID.
  sub_jobs.[N].job_id
    string    Task ID.
  sub_jobs.[N].process
    integer    Task progress.
  sub_jobs.[N].attach_user
    string    Associate user.
  sub_jobs.[N].entity
    string    Operation object.
  sub_jobs.[N].ip_address
    string    IP address.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "begin_time": "2025-04-28T09:53:55Z",
  "end_time": "2025-04-28T10:01:46Z",
  "id": "3eeb93ab-3bd0-431e-8260-94733f216785",
  "job_type": "createDesktops",
  "status": "COMPLETE",
  "sub_jobs": [
    {
      "begin_time": "2025-04-28T09:54:27Z",
      "end_time": "2025-04-28T10:01:45Z",
      "entities": {
        "desktop_id": "cf0a55ac-ca64-4e20-999c-ce9b68a80f61",
        "ip_address": "10.1.0.169",
        "product_id": "workspace.x86.ultimate.xlarge2",
        "user_name": "LOCAL\\dsa"
      },
      "error_code": "",
      "fail_reason": "",
      "id": "362767c6-691c-473d-b533-af80af26a00a",
      "job_id": "3eeb93ab-3bd0-431e-8260-94733f216785",
      "job_type": "createDesktops",
      "process": 100,
      "status": "SUCCESS"
    }
  ],
  "sub_jobs_total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
