# ShowTaskStatistics

This API is used to query task statistics.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/common/task-statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_type
    required    string    query    Service type. Its value can be:
      - cluster_scan: cluster scan task
      - iac_scan: IAC scan task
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
hcloud HSS ShowTaskStatistics --cli-profile=profileName --project_id=value --task_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total number of executed tasks
  running_num
    integer    Number of tasks being scanned
  last_task_start_time
    integer    Time when the latest scan job was created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "last_task_start_time": 1745311451000,
  "running_num": 1,
  "total_num": 17
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
