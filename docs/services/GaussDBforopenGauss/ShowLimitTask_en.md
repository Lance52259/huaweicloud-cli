# ShowLimitTask

This API is used to query SQL throttling task details based on search criteria.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/limit-task/{{task_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --task_id
    required    string    path    **Definition**:
    Throttling task ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud GaussDBforopenGauss ShowLimitTask --cli-profile=profileName --project_id=value --instance_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_name
    string    **Definition**:
    Throttling task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  limit_type
    string    **Definition**:
    Throttling task type.
    **Constraints**:
    N/A
    **Range**:
    SQL_ID: SQL ID of the template  SQL_TYPE: SQL type  SESSION_ACTIVE_MAX_COUNT: usage threshold
    **Default Value**:
    N/A
  parallel_size
    integer    **Definition**:
    Maximum concurrency.
    **Constraints**:
    N/A
    **Range**:
    [0, 2147483647]
    **Default Value**:
    N/A
  start_time
    string    **Definition**:
    Start time of the throttling task in the format of yyyy-mm-ddThh:mm:ss+0000 (UTC time).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  end_time
    string    **Definition**:
    End time of the throttling task in the format of yyyy-mm-ddThh:mm:ss+0000 (UTC time).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  task_running_time
    integer    **Definition**:
    Running duration of a throttling task.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  limit_count
    integer    **Definition**:
    Throttling times.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  rule_name
    string    **Definition**:
    Rule name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  memory_utilization
    integer    **Definition**:
    Memory usage. This parameter is returned only when the task type is SESSION_ACTIVE_MAX_COUNT.
    **Constraints**:
    N/A
    **Range**:
    [0,100)
    **Default Value**:
    N/A
  cpu_utilization
    integer    **Definition**:
    CPU usage. This parameter is returned only when the task type is SESSION_ACTIVE_MAX_COUNT.
    **Constraints**:
    N/A
    **Range**:
    [0,100)
    **Default Value**:
    N/A
  limit_task_rule_info_list.[N].node_id
    string    **Definition**:
    Node ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  limit_task_rule_info_list.[N].rule_id
    string    **Definition**:
    Throttling task ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  limit_task_rule_info_list.[N].status
    string    **Definition**:
    Throttling task status.
    **Constraints**:
    N/A
    **Range**:
    CREATING: The task is being created.  UPDATING: The data is being updated.  DELETING: The data is being deleted.  WAIT_EXECUTE: The task is in the waiting state.  EXECUTING: The task is being executed.  TIME_OVER: The operation timed out.  DELETED: The object has been deleted.  CREATE_FAILED: The creation operation failed.  UPDATE_FAILED: The update operation failed.  DELETE_FAILED: The deletion operation failed.  EXCEPTION: An exception or error occurred during the operation.  NODE_SHUT_DOWN: The node has been shut down.   The value can be CREATING, UPDATING, DELETING, WAIT_EXECUTE, EXECUTING, TIME_OVER, DELETED, CREATE_FAILED, UPDATE_FAILED, DELETE_FAILED, EXCEPTION, or NODE_SHUT_DOWN.
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "end_time": "2023-06-07T01:47:20+0800",
  "limit_count": 10000,
  "limit_task_rule_info_list": [
    {
      "node_id": "test1",
      "rule_id": 9,
      "status": "WAIT_EXCUTE"
    }
  ],
  "limit_type": "SQL_ID",
  "parallel_size": 100,
  "rule_name": "dsa48119d86512e0000bin066a1a27",
  "start_time": "2023-06-06T01:47:20+0800",
  "task_name": "test1",
  "task_running_time": 1000
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
