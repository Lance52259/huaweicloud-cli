# ListFactoryTaskCompletion

This API is used to query the tasks completed on a specified daythe current day, the previous daythe previous day of a specified day, and over the last seven days of a specified day.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/factory/monitor/task-completion-data`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    optional    string    header    workspace id
  --type
    optional    string    query    The type of query task, default to all, queries all tasks.
    Types include: Dummy、CDM Job、MRS Hive SQL、MRS Spark SQL、MRS Impala SQL、DLI SQL、DLI Spark、Python、DWS SQL、Shell、MRS ClickHouse、MRS HetuEngine
```

## Examples

```bash
hcloud DataArtsStudio ListFactoryTaskCompletion --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  yesterday.[N].record_time
    integer    Full time points
  yesterday.[N].task_completion_num
    integer    The number of tasks completed by the current time point
  average.[N].record_time
    integer    Full time points
  average.[N].task_completion_num
    integer    The number of tasks completed by the current time point
  today.[N].record_time
    integer    Full time points
  today.[N].task_completion_num
    integer    The number of tasks completed by the current time point
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "average": [
    "string"
  ],
  "today": [
    "string"
  ],
  "yesterday": [
    "string"
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLF.20990",
  "error_msg": "Cannot perform the operation because the release package has been released."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
