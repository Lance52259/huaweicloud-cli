# ListIndexUsageExportTasks

get index usage export task list

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/index-usage/get-index-usage-export-task-list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --cur_page
    optional    integer    query    current page
  --per_page
    optional    integer    query    page size
```

## Examples

```bash
hcloud DAS ListIndexUsageExportTasks --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total count
  task_list.[N].task_id
    integer    Task ID
  task_list.[N].instance_id
    string    Instance ID
  task_list.[N].task_status
    integer    Task status
  task_list.[N].create_at
    integer    Creation time
  task_list.[N].download_url
    string    download URL
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
