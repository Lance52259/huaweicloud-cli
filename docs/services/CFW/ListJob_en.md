# ListJob

This API is used to obtain the status of a CFW task.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v3/{{project_id}}/jobs/{{job_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    **Definition**
    Task ID returned when a pay-per-use firewall is created. You can obtain the task ID by calling the [API for creating a firewall](CreateFirewall.xml). Its value is obtained from **job_id** in the return value.
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CFW ListJob --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    **Definition**
    ID of the task for creating a pay-per-use firewall.
    **Range**
    N/A
  data.status
    string    **Definition**
    Task execution status, which indicates whether a firewall is successfully created.
    **Range**
    - **Running**: The task is being executed.
    - **Success**: The task is executed successfully.
    - **Failed**: The task failed to be executed.
  data.begin_time
    string    **Definition**
    Creation time.
    **Range**
    The format is yyyy-mm-ddThh:mm:ssZ. T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
    Example:
    - **2023-10-26T10:30:00Z** indicates 10:30:00 on October 26, 2023, UTC time.
    - **2023-10-26T10:30:00+0800** indicates 10:30:00 on October 26, 2023, 8 hours ahead of UTC time, that is, Beijing time.
  data.end_time
    string    **Definition**
    End time.
    **Range**
    The format is yyyy-mm-ddThh:mm:ssZ. T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
    Example:
    - **2023-10-26T10:30:00Z** indicates 10:30:00 on October 26, 2023, UTC time.
    - **2023-10-26T10:30:00+0800** indicates 10:30:00 on October 26, 2023, 8 hours ahead of UTC time, that is, Beijing time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "begin_time": 1641370501000,
    "end_time": 1641370515000,
    "id": "f588ce71-e26c-400d-8981-f854355f6849",
    "status": "Success"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
