# ShowExportTask

This API is used to query export tasks.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/event/export-task/{{task_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    **Definition**
    Export task ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
```

## Examples

```bash
hcloud HSS ShowExportTask --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    **Definition**
    Task ID
    **Range**
    Length: 1 to 64 characters
  task_name
    string    **Definition**
    Task Name
    **Range**
    The value can contain 1 to 128 characters.
  task_status
    string    **Definition**
    Status of the export task.
    **Range**
    - **success**
    - **failure**
    - **running**: The task is being executed.
  file_id
    string    **Definition**
    File ID.
    **Range**
    The value can contain 1 to 64 characters.
  file_name
    string    **Definition**
    File Name
    **Range**
    The value can contain 1 to 255 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "file_id": "0d014482-320c-4756-813a-a14b15651f6e7f",
  "file_name": "hss-event-zh-156414651.zip",
  "task_id": "41d200ee-6f9c-4855-9936-e50b94561544",
  "task_name": "event_host_17156456152_export_task",
  "task_status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
