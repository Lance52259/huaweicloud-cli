# ShowActions

This API is used to obtain information about allowed, not allowed, and current operations of a specified task.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/{{job_id}}/actions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
```

## Examples

```bash
hcloud DRS ShowActions/v5 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_action.available_actions.[N]
    array<string>    The set of operation commands that can be executed for a task.
    - CREATE: indicates the operation command for creating a task.
    - CHOOSE_OBJECT: indicates the operation command for selecting objects during the incremental task editing.
    - PRE_CHECK: indicates the operation command for pre-check.
    - CHANGE_MODE: indicates the operation command for changing the task mode.
    - FREE_RESOURCE: indicates the operation command for releasing resources.
    - MODIFY_DB_CONFIG: indicates the operation command for modifying database configurations.
    - RESET_DB_PWD: indicates the operation command for resetting the password of the source or destination database.
    - MODIFY_CONFIGURATION: indicates the operation command for modifying task configurations.
    - PAUSE: indicates the operation command for pausing a task.
    - START: indicates the operation command for starting a task.
    - CHANGE: indicates the operation command for modifying a task.
    - RETRY: indicates the operation command for retrying a task.
    - RESET: indicates the operation command for resetting a task.
    - DELETE: indicates the operation command for deleting a task.
    - PRE_CHECK: indicates the operation command for performing a pre-check.
    - SWITCH_OVER: indicates the operation command for performing a DR switchover.
    - START_INCR: indicates the operation command for starting an incremental Cassandra task.
    - MODIFY_TASK_NUMBER: indicates the operation command for modifying the number of Cassandra threads.
    - CONTINUE_JOB: indicates the operation command for resuming a failed or stopped task from Oracle to GaussDB distributed.
    - STOP_JOB: indicates the operation command for stopping a task from Oracle to GaussDB distributed.
    - CONTINUE_CAPTURE: indicates the operation command for starting data capture.
    - STOP_CAPTURE: indicates the operation command for stopping data capture.
    - CONTINUE_APPLY: indicates the operation command for starting data replay.
    - STOP_APPLY: indicates the operation command for stopping data replay.
    - PAY_ORDER: indicates the operation command for paying a yearly/monthly order.
    - UNSUBSCRIBE: indicates the operation command for unsubscribing from a yearly/monthly subscription.
    - TO_PERIOD: indicates the operation command for changing the billing mode from pay-per-use to yearly/monthly.
    - TO_RENEW: indicates the operation command for renewing a yearly/monthly subscription.
    - ORDER_INFO: indicates the operation command for querying order details.
    - CHANGE_FLAVOR: indicates the operation command for changing task specifications.
    - CLONE: indicates the operation command for cloning a task.
  job_action.unavailable_actions.[N]
    array<string>    The set of operation commands that can be executed for a task.
    - CREATE: indicates the operation command for creating a task.
    - CHOOSE_OBJECT: indicates the operation command for selecting objects during the incremental task editing.
    - PRE_CHECK: indicates the operation command for pre-check.
    - CHANGE_MODE: indicates the operation command for changing the task mode.
    - FREE_RESOURCE: indicates the operation command for releasing resources.
    - MODIFY_DB_CONFIG: indicates the operation command for modifying database configurations.
    - RESET_DB_PWD: indicates the operation command for resetting the password of the source or destination database.
    - MODIFY_CONFIGURATION: indicates the operation command for modifying task configurations.
    - PAUSE: indicates the operation command for pausing a task.
    - START: indicates the operation command for starting a task.
    - CHANGE: indicates the operation command for modifying a task.
    - RETRY: indicates the operation command for retrying a task.
    - RESET: indicates the operation command for resetting a task.
    - DELETE: indicates the operation command for deleting a task.
    - PRE_CHECK: indicates the operation command for performing a pre-check.
    - SWITCH_OVER: indicates the operation command for performing a DR switchover.
    - START_INCR: indicates the operation command for starting an incremental Cassandra task.
    - MODIFY_TASK_NUMBER: indicates the operation command for modifying the number of Cassandra threads.
    - CONTINUE_JOB: indicates the operation command for resuming a failed or stopped task from Oracle to GaussDB distributed.
    - STOP_JOB: indicates the operation command for stopping a task from Oracle to GaussDB distributed.
    - CONTINUE_CAPTURE: indicates the operation command for starting data capture.
    - STOP_CAPTURE: indicates the operation command for stopping data capture.
    - CONTINUE_APPLY: indicates the operation command for starting data replay.
    - STOP_APPLY: indicates the operation command for stopping data replay.
    - PAY_ORDER: indicates the operation command for paying a yearly/monthly order.
    - UNSUBSCRIBE: indicates the operation command for unsubscribing from a yearly/monthly subscription.
    - TO_PERIOD: indicates the operation command for changing the billing mode from pay-per-use to yearly/monthly.
    - TO_RENEW: indicates the operation command for renewing a yearly/monthly subscription.
    - ORDER_INFO: indicates the operation command for querying order details.
    - CHANGE_FLAVOR: indicates the operation command for changing task specifications.
    - CLONE: indicates the operation command for cloning a task.
  job_action.current_action
    string    Current operation command of a task. The value can be:
    - API_CONFIGURATION_ACTION: indicates the operation command for calling a configuration API of a task.
    - CHANGE: indicates the operation command for modifying a task.
    - CHANGE_MODE: indicates the operation command for changing the task mode.
    - CHOOSE_OBJECT: indicates the operation command for selecting an object.
    - CLONE: indicates the operation command for cloning a task.
    - CONTINUE_APPLY: indicates the operation command for starting data replay. This parameter is available for synchronization from Oracle to GaussDB distributed.
    - CONTINUE_CAPTURE: indicates the operation command for starting data capture. This parameter is available for synchronization from Oracle to GaussDB distributed.
    - CONTINUE_JOB: indicates the operation command for resuming a failed or stopped task. This parameter is available for synchronization from Oracle to GaussDB distributed.
    - CREATE: indicates the operation command for creating a task.
    - DELETE: indicates the operation command for deleting a task.
    - FREE_RESOURCE: indicates the operation command for releasing resources.
    - JUMP_RETRY: indicates the operation command for skipping a resumable task.
    - MODIFY_CONFIGURATION: indicates the operation command for modifying task configurations.
    - MODIFY_DB_CONFIG: indicates the operation command for modifying database configurations.
    - MODIFY_TASK_NUMBER: indicates the operation command for modifying the number of threads.
    - NODE_FLAVOR_MODIFY: indicates the operation command for changing node specifications.
    - ORDER_INFO: indicates the operation command for querying order details.
    - PAUSE: indicates the operation command for pausing a task.
    - PAY_ORDER: indicates the operation command for paying a yearly/monthly order.
    - PRE_CHECK: indicates the operation command for pre-check.
    - QUERY_PRE_CHECK: indicates the operation command for querying the precheck result.
    - RESET: indicates the operation command for resetting a task.
    - RESET_DB_PWD: indicates the operation command for resetting the password of the source or destination database.
    - RETRY: indicates the operation command for retrying a task.
    - START: indicates the operation command for starting a task.
    - START_INCR: indicates the operation command for starting an incremental task.
    - STOP_APPLY: Stop replay. indicates the operation command for stopping data replay. This parameter is available for synchronization from Oracle to GaussDB distributed.
    - STOP_CAPTURE: Stop capturing data. indicates the operation command for stopping data capture. This parameter is available for synchronization from Oracle to GaussDB distributed.
    - STOP_JOB: indicates the operation command for stopping a task. This parameter is available for synchronization from Oracle to GaussDB distributed.
    - SWITCH_OVER: indicates the operation command for performing a DR switchover.
    - TO_PERIOD: indicates the operation command for changing the billing mode to yearly/monthly.
    - TO_RENEW: indicates the operation command for renewing a yearly/monthly task.
    - UNSUBSCRIBE: indicates the operation command for unsubscribing from a yearly/monthly task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_action": {
    "available_actions": [
      "CREATE",
      "CHOOSE_OBJECT",
      "PRE_CHECK"
    ],
    "current_action": "SWITCH_OVER",
    "unavailable_actions": [
      "START",
      "QUICK_START",
      "CHANGE",
      "RETRY"
    ]
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
