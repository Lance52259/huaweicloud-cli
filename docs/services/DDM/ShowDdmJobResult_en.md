# ShowDdmJobResult

Obtain information about a task with a specified ID in the DDM task center.

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/jobs/{{job_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    Task ID.
```

## Examples

```bash
hcloud DDM ShowDdmJobResult --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job.created_time
    string    Creation time in the "yyyy-mm-ddThh:mm:ssZ" format.
    
    T is the separator between the calendar and the hourly notation of time.
    Z indicates the time zone offset. For example, in the Beijing time zone, the offset is +0800.
  job.end_time
    string    End time. The format is yyyy-mm-ddThh:mm:ssZ.
    
    T is the separator between the calendar and the hourly notation of time.
    Z indicates the time zone offset. For example, in the Beijing time zone, the offset is +0800.
  job.id
    string    Task ID.
  job.instance.id
    string    Instance ID.
  job.instance.name
    string    Instance name.
  job.name
    string    Task ID.
  job.process
    string    Task execution progress.
    
    The execution progress (such as "60%", indicating the task execution progress is 60%) is displayed only when the task is being executed. Otherwise, "" is returned.
  job.status
    string    Task execution status. The value can be:
    
    Running: The task is being executed.
    Completed: The task is successfully executed.
    Failed: The task fails to be executed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job": {
    "created_time": "2018-08-06T10:41:14+0000",
    "end_time": "2018-08-06T16:41:14+0000",
    "id": "31b8ae23-c687-4d80-b7b4-42a66c9bb886",
    "instance": {
      "id": "a48e43ff268f4c0e879652d65e63d0fbin09",
      "name": "DDM-test"
    },
    "name": "CreateInstance",
    "process": "60%",
    "status": "Running"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
