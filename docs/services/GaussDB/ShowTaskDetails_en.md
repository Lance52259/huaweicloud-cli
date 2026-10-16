# ShowTaskDetails

This API is used to query details about a TaurusDB asynchronous task.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/task-center-detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Instance ID, which uniquely identifies an instance.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --job_id
    required    string    query    **Definition**
    
    Task ID.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
  --job_name
    required    string    query    **Definition**
    
    Task name.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
```

## Examples

1. Run `hcloud GaussDB ShowTaskDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowTaskDetails --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "job_id": "value",
    "job_name": "value"
  }
}
```

```bash
hcloud GaussDB ShowTaskDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instance_id
    string    **Definition**
    
    Instance ID.
    
    **Range**
    
    N/A
  instance_name
    string    **Definition**
    
    Instance name.
    
    **Range**
    
    N/A
  job_id
    string    **Definition**
    
    Task ID.
    
    **Range**
    
    N/A
  job_name
    string    **Definition**
    
    Task name.
    
    **Range**
    
    N/A
  status
    string    **Definition**
    
    Task status.
    
    **Range**
    
      - Pending
      - Running
      - Completed
  sub_task_list.[N].sub_task_name
    string    **Definition**
    
    Subtask name.
    
    **Range**
    
    N/A
  sub_task_list.[N].percent
    string    **Definition**
    
    Subtask progress, in percentage.
    
    **Range**
    
    0–100
  sub_task_list.[N].status
    string    **Definition**
    
    Subtask status.
    
    **Range**
    
    - Pending
    - Running
    - Completed
  sub_task_list.[N].remaining_time
    string    **Definition**
    
    Remaining time, in seconds.
    
    **Range**
    
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_id": "a23fb62bd61e4e9e9636fd2225f395bein07",
  "instance_name": "taurusdb-12cd",
  "job_id": "866b2273-f5ce-44bd-bc10-949baeb22163",
  "job_name": "RestoreTaurusInInstanceToExisted",
  "sub_task_list": [
    {
      "percent": 19,
      "remaining_time": 66,
      "status": "complete",
      "sub_task_name": "INIT"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
