# ListTaskLogs

This API is used to query the list of real-time processing integration job logs.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/migration/tasks/{{task_id}}/logs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --task_id
    required    string    path    Job ID.
  --path
    optional    string    query    Directory path.
```

## Examples

1. Run `hcloud DataArtsStudio ListTaskLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListTaskLogs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value",
    "task_id": "value"
  },
  "query": {
    "path": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListTaskLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is successful.
  message
    string    Response message.
  task_logs_content_list.[N].is_success
    boolean    Whether the request is successful.
  task_logs_content_list.[N].message
    string    Response message.
  task_logs_content_list.[N].prefix
    string    Log path prefix.
  task_logs_content_list.[N].time
    string    Log time.
  task_logs_content_list.[N].files.[N].file_name
    string    File name.
  task_logs_content_list.[N].files.[N].file_type
    string    File type. Options:
    - **DIRECTORY**: Directory.
    - **FILE**: File.
  task_logs_content_list.[N].files.[N].file_size
    integer    File size, in bytes.
  task_logs_content_list.[N].files.[N].display_name
    string    File display name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "Log list queried successfully.",
  "task_logs_content_list": [
    {
      "files": [
        {
          "display_name": "jobmanager",
          "file_name": "jobmanager",
          "file_size": 0,
          "file_type": "DIRECTORY"
        },
        {
          "display_name": "taskmanager-1-1",
          "file_name": "taskmanager-1-1",
          "file_size": 0,
          "file_type": "DIRECTORY"
        }
      ],
      "prefix": "2023-03-06_17-36-54",
      "time": "2023-03-06 17:36:54"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DMR.00002",
  "error_msg": "Job does not exist."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
