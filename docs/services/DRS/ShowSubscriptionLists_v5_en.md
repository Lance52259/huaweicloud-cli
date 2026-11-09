# ShowSubscriptionLists

This API is used to query subscription tasks by enterprise project, engine type, network type, task status, task name, or task ID.

- Service: DRS (DRS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/subscriptions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --limit
    optional    integer    query    Maximum number of records that can be returned. The default value is **10**.
  --offset
    optional    integer    query    Offset. The records after this offset will be queried. The default value is **0**.
  --job_type
    required    string    body    Task scenario.
  --begin_at
    optional    string    body    Consumption time.
  --description
    optional    string    body    Description.
  --engine_type
    optional    string    body    Engine type.
  --enterprise_project_id
    optional    string    body    Enterprise project ID. Default value: "", indicating that all enterprise project tasks are queried.
  --instance_ids.[N]
    optional    array<string>    body    List of DB instance IDs. A maximum of 10 IDs are supported.
  --instance_ip
    optional    string    body    DB instance IP address.
  --is_billing
    optional    boolean    body    Billing mode. The options are **Yes**, **No**, and **All**. If this parameter is left blank, all billing modes are supported.
  --name
    optional    string    body    Task ID or name.
  --net_type
    optional    string    body    Network type.
  --service_name
    optional    string    body    Service name.
  --sort_dir
    optional    string    body    Result sorting order. The value can be **desc** (descending order) or **asc** (ascending order). The default value is **desc**.
  --sort_key
    optional    string    body    The keyword based on which the returned results are sorted. The default value is **create_time**.
  --status
    optional    string    body    Task status.
  --tags.{*}
    optional    string    body    Tag.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ShowSubscriptionLists/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ShowSubscriptionLists/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "begin_at": "string",
    "description": "string",
    "engine_type": "string",
    "enterprise_project_id": "string",
    "instance_ids": [
      {}
    ],
    "instance_ip": "string",
    "is_billing": true,
    "job_type": "string",
    "name": "string",
    "net_type": "string",
    "service_name": "string",
    "sort_dir": "string",
    "sort_key": "string",
    "status": "string",
    "tags": {
      "{*}": "value"
    }
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ShowSubscriptionLists/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of items in the list, which is irrelevant to pagination.
  jobs.id
    string    Task ID.
  jobs.name
    string    Task name.
  jobs.status
    string    Task status.
  jobs.create_time
    string    Task creation time.
  jobs.begin_time
    string    Consumption start time.
  jobs.description
    string    Task description.
  jobs.now_time
    string    Current time.
  jobs.job_action.available_actions.[N]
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
  jobs.job_action.unavailable_actions.[N]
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
  jobs.job_action.current_action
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
  jobs.enterprise_project_id
    string    Enterprise project ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
    {
      "begin_time": null,
      "create_time": "1764225816102",
      "description": null,
      "enterprise_project_id": "0",
      "id": "a24fd980-92cb-4fbb-ab0a-34815115b14d",
      "job_action": {
        "available_actions": [
          "FREE_RESOURCE",
          "PRE_CHECK",
          "MODIFY_CONFIGURATION",
          "CHANGE"
        ],
        "current_action": null,
        "unavailable_actions": [
          "CREATE",
          "START",
          "CHOOSE_OBJECT",
          "RETRY",
          "RESET",
          "DELETE",
          "QUERY_PRE_CHECK",
          "CHANGE_MODE",
          "MODIFY_DB_CONFIG",
          "SWITCH_OVER",
          "RESET_DB_PWD",
          "PAUSE",
          "JUMP_RETRY",
          "START_INCR",
          "MODIFY_TASK_NUMBER",
          "CONTINUE_JOB",
          "STOP_JOB",
          "CONTINUE_CAPTURE",
          "STOP_CAPTURE",
          "CONTINUE_APPLY",
          "API_CONFIGURATION_ACTION",
          "STOP_APPLY",
          "PAY_ORDER",
          "UNSUBSCRIBE",
          "TO_PERIOD",
          "TO_RENEW",
          "ORDER_INFO",
          "CLONE"
        ]
      },
      "name": "DRS-4885",
      "now_time": "1764300104574",
      "status": "CONFIGURATION"
    },
    {
      "begintime": "1758859045000",
      "createtime": "1758857715673",
      "description": "RDS instance name: Auto-Single-src-57-dr-1",
      "enterprise_project_id": "0",
      "id": "09f1b3a6-e69f-4f07-aad9-1dd6b40b0d87",
      "job_action": {
        "available_actions": [
          "FREE_RESOURCE",
          "PRE_CHECK",
          "MODIFY_CONFIGURATION",
          "CHANGE"
        ],
        "current_action": null,
        "unavailable_actions": [
          "CREATE",
          "START",
          "CHOOSE_OBJECT",
          "RETRY",
          "RESET",
          "DELETE",
          "QUERY_PRE_CHECK",
          "CHANGE_MODE",
          "MODIFY_DB_CONFIG",
          "SWITCH_OVER",
          "RESET_DB_PWD",
          "PAUSE",
          "JUMP_RETRY",
          "START_INCR",
          "MODIFY_TASK_NUMBER",
          "CONTINUE_JOB",
          "STOP_JOB",
          "CONTINUE_CAPTURE",
          "STOP_CAPTURE",
          "CONTINUE_APPLY",
          "API_CONFIGURATION_ACTION",
          "STOP_APPLY",
          "PAY_ORDER",
          "UNSUBSCRIBE",
          "TO_PERIOD",
          "TO_RENEW",
          "ORDER_INFO",
          "CLONE"
        ]
      },
      "name": "DRS-8845",
      "nowtime": "1764300104574",
      "status": "STARTJOBING"
    }
  ],
  "total_count": 2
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
