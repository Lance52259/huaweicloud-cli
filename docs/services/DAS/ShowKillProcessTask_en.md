# ShowKillProcessTask

Query Kill process task

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/auto-flow/query-kill-process-task`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
```

## Examples

```bash
hcloud DAS ShowKillProcessTask --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  sql_killing_task_resp_list.[N].user
    string    Username
  sql_killing_task_resp_list.[N].host
    string    host address
  sql_killing_task_resp_list.[N].db
    string    Database
  sql_killing_task_resp_list.[N].info
    string    Information
  sql_killing_task_resp_list.[N].command
    string    Command line
  sql_killing_task_resp_list.[N].time
    integer    Count
  sql_killing_task_resp_list.[N].task_id
    integer    Task ID
  sql_killing_task_resp_list.[N].task_type
    string    Task type
  sql_killing_task_resp_list.[N].task_duration
    integer    Task duration
  sql_killing_task_resp_list.[N].task_state
    integer    Task status
  sql_killing_task_resp_list.[N].start_time
    integer    Start time
  sql_killing_task_resp_list.[N].end_time
    integer    End time
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
