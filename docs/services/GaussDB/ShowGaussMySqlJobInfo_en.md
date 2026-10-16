# ShowGaussMySqlJobInfo

This API is used to obtain information about a task with a specified ID in the TaurusDB task center.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/jobs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --id
    required    string    query    Task ID.
```

## Examples

```bash
hcloud GaussDB ShowGaussMySqlJobInfo --cli-profile=profileName --project_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job.id
    string    Task ID.
  job.name
    string    Task name.
  job.status
    string    Task execution status.
    
    Value:
    - **Pending**: The task is delayed and not executed.
    - **Running**: The task is being executed.
    - **Completed**: The task is successfully executed.
    -**Failed**: The task failed to be executed.
  job.created
    string    Creation time. The format is yyyy-mm-ddThh:mm:ssZ.
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
    
    The value is empty unless the instance creation is complete.
  job.ended
    string    End time. The format is yyyy-mm-ddThh:mm:ssZ.
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
    
    The value is empty unless the instance creation is complete.
  job.process
    string    Task execution progress. The execution progress (such as **60%**) is displayed only when the task is being executed. Otherwise, **""** is returned.
  job.instance.id
    string    Instance ID.
  job.instance.name
    string    Instance name.
  job.entities
    object    Displayed information varies depending on tasks.
  job.fail_reason
    string    Task failure information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job": {
    "created": "2018-08-06T10:41:14+0800",
    "ended": "2018-08-06T16:41:14+0000",
    "entities": {
      "instance": {
        "datastore": {
          "type": "gaussdb-mysql",
          "version": "8.0"
        },
        "endpoint": "192.168.1.203:3306",
        "type": "Cluster"
      },
      "resource_ids": [
        "a48e43ff268f4c0e879652d65e63d0fbin07.vm",
        "a48e43ff268f4c0e879652d65e63d0fbin07.volume"
      ]
    },
    "id": "31b8ae23-c687-4d80-b7b4-42a66c9bb886",
    "instance": {
      "id": "a48e43ff268f4c0e879652d65e63d0fbin07",
      "name": "DO-NOT-TOUCH-mgr2-mysql-single"
    },
    "name": "CreateGaussDBforMySQLInstance",
    "process": "",
    "status": "Completed"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
