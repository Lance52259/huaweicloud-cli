# ListQueryExportTask

This API is used to query export tasks.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/export-task/{{task_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    Region ID
  --task_id
    required    string    path    Task ID.
  --enterprise_project_id
    optional    string    query    ID of the enterprise project that a server belongs.
    An enterprise project can be configured only after the enterprise project function is enabled.
    Enterprise project ID. The value **0** indicates the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you have only the permission on an enterprise project, you need to transfer the enterprise project ID to query the server in the enterprise project. Otherwise, an error is reported due to insufficient permission.
```

## Examples

```bash
hcloud HSS ListQueryExportTask --cli-profile=profileName --project_id=value --task_id=value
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
  "file_id": "b3e83d25-d92f-4963-a293-e056e81ec44d",
  "file_name": "hss-vul-vul-zh-xxxxxxxx.zip",
  "task_id": "94ad7efb-xxxxx-46ed-99bf-dcd8c1c75dc2",
  "task_name": "vul_vul_xxxxxxx_export_task",
  "task_status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
