# ShowJob

This API is used to query the status of a task.

- Service: CPH (CPH)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cloud-phone/jobs/{{job_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    Specifies the task ID.
```

## Examples

```bash
hcloud CPH ShowJob --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique request ID.
  job_id
    string    Specifies the unique ID of a task.
  begin_time
    string    Specifies when the task processing started. The UTC time is in *YYYY-MM-DDTHH:MM:SSZ* format.
  end_time
    string    Specifies when the task processing ended. The UTC time is in *YYYY-MM-DDTHH:MM:SSZ* format.
  status
    integer    Task status.
    - 1: running
    - 2: success
    - -1: failure
  phone_id
    string    Specifies the unique ID of a cloud phone. This parameter is contained in tasks related to cloud phones.
  server_id
    string    Specifies the unique ID of a cloud phone server. This parameter is contained in tasks related to cloud phone servers.
  error_msg
    string    Specifies the error message returned for the task.
  error_code
    string    Task error code.
  execute_msg
    string    Specifies the content returned after a task is executed. The value can contain a maximum of 1,024 bytes.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "begin_time": "2019-04-26T07:00:00Z",
  "end_time": "2019-04-26T07:00:06Z",
  "error_code": null,
  "error_msg": null,
  "execute_msg": null,
  "job_id": "6837531fd3f54550927b930180a706bf",
  "phone_id": "9b28fbe50ded4060b8149a47e55dba82",
  "request_id": "2676a3b4f7df49c297c6775989806d32",
  "status": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
