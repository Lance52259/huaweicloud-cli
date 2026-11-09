# ShowJobList

This API is used to query tenant tasks by engine type, network type, task status, task name, or task ID.

- Service: DRS (DRS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --cur_page
    required    integer    body    Page index.
  --db_use_type
    required    string    body    The migration scenario. The value can be migration (real-time migration), sync (real-time synchronization), or cloudDataGuard (real-time disaster recovery).
  --per_page
    required    integer    body    Number of records on each page.
  --engine_type
    optional    string    body    Engine type. The value can be mysql (migration or synchronization). mongodb: used for migration. cloudDataGuard-mysql: used for DR
  --enterprise_project_id
    optional    string    body    Enterprise projects
  --instance_ids.[N]
    optional    array<string>    body    List of DB instance IDs. A maximum of 10 IDs are supported.
  --instance_ip
    optional    string    body    IP address bound to a DRS task
  --name
    optional    string    body    Name or ID. You can enter a maximum of 100 task IDs separated by commas (,).
  --net_type
    optional    string    body    Network type.
  --service_name
    optional    string    body    This parameter is used when EPS is enabled. The value is eps.
  --status
    optional    string    body    Specifies the job status.
    - CREATING: The task is being created.
    - CREATE_FAILED: The creation fails.
    - CONFIGURATION: being configured
    - STARTJOBING: starting
    - WAITING_FOR_START: The task is waiting to be started.
    - START_JOB_FAILED: The startup fails.
    - PAUSING: suspended
    - FULL_TRANSFER_STARTED: full start (initialization in DR scenarios)
    - FULL_TRANSFER_FAILED: full failure (initialization failure in DR scenarios)
    - FULL_TRANSFER_COMPLETE: full completion. In the DR scenario, the initialization is complete.
    - INCRE_TRANSFER_STARTED: Incremental backup starts. In DR scenarios, the value is DR.
    - INCRE_TRANSFER_FAILED: The incremental backup fails. In the DR scenario, the DR is abnormal.
    - RELEASE_RESOURCE_STARTED: The task is being stopped.
    - RELEASE_RESOURCE_FAILED: Stop task failed.
    - RELEASE_RESOURCE_COMPLETE: The task is stopped.
    - REBUILD_NODE_STARTED: The fault is being rectified.
    - REBUILD_NODE_FAILED: The fault fails to be rectified.
    - CHANGE_JOB_STARTED: The task is being changed.
    - CHANGE_JOB_FAILED: Change task failed.
    - DELETED: The task is deleted.
    - CHILD_TRANSFER_STARTING: The subtask is being started.
    - CHILD_TRANSFER_STARTED: The subtask is being migrated.
    - CHILD_TRANSFER_COMPLETE: The subtask migration is complete.
    - CHILD_TRANSFER_FAILED: Failed to edit the subtask.
    - RELEASE_CHILD_TRANSFER_STARTED: The subtask is being edited.
    - RELEASE_CHILD_TRANSFER_COMPLETE: The subtask has been edited.
    - NODE_UPGRADE_START: The upgrade starts.
    - NODE_UPGRADE_COMPLETE: The upgrade is complete.
    - NODE_UPGRADE_FAILED: The upgrade fails.
  --tags.{*}
    optional    string    body    Tags.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ShowJobList/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ShowJobList/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cur_page": 0,
    "db_use_type": "migration",
    "engine_type": "mysql",
    "enterprise_project_id": "string",
    "instance_ids": [
      {}
    ],
    "instance_ip": "string",
    "name": "string",
    "net_type": "vpn",
    "per_page": 0,
    "service_name": "string",
    "status": "CREATING",
    "tags": {
      "{*}": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ShowJobList/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_record
    integer    Total tasks
  jobs.[N].id
    string    Task ID.
  jobs.[N].name
    string    Task name.
  jobs.[N].status
    string    Specifies the job status.
    - CREATING: The task is being created.
    - CREATE_FAILED: The creation fails.
    - CONFIGURATION: being configured
    - STARTJOBING: starting
    - WAITING_FOR_START: The task is waiting to be started.
    - START_JOB_FAILED: The startup fails.
    - PAUSING: suspended
    - FULL_TRANSFER_STARTED: full start (initialization in DR scenarios)
    - FULL_TRANSFER_FAILED: full failure (initialization failure in DR scenarios)
    - FULL_TRANSFER_COMPLETE: full completion. In the DR scenario, the initialization is complete.
    - INCRE_TRANSFER_STARTED: Incremental backup starts. In DR scenarios, the value is DR.
    - INCRE_TRANSFER_FAILED: The incremental backup fails. In the DR scenario, the DR is abnormal.
    - RELEASE_RESOURCE_STARTED: The task is being stopped.
    - RELEASE_RESOURCE_FAILED: Stop task failed.
    - RELEASE_RESOURCE_COMPLETE: The task is stopped.
    - REBUILD_NODE_STARTED: The fault is being rectified.
    - REBUILD_NODE_FAILED: The fault fails to be rectified.
    - CHANGE_JOB_STARTED: The task is being changed.
    - CHANGE_JOB_FAILED: Change task failed.
    - DELETED: The task is deleted.
    - CHILD_TRANSFER_STARTING: The subtask is being started.
    - CHILD_TRANSFER_STARTED: The subtask is being migrated.
    - CHILD_TRANSFER_COMPLETE: The subtask migration is complete.
    - CHILD_TRANSFER_FAILED: Failed to edit the subtask.
    - RELEASE_CHILD_TRANSFER_STARTED: The subtask is being edited.
    - RELEASE_CHILD_TRANSFER_COMPLETE: The subtask has been edited.
    - NODE_UPGRADE_START: The upgrade starts.
    - NODE_UPGRADE_COMPLETE: The upgrade is complete.
    - NODE_UPGRADE_FAILED: The upgrade fails.
  jobs.[N].create_time
    string    Task creation time.
  jobs.[N].description
    string    Task description
  jobs.[N].engine_type
    string    Engine type.
  jobs.[N].net_type
    string    Network type.
  jobs.[N].billing_tag
    boolean    Charging field.
  jobs.[N].job_direction
    string    Migration direction.
  jobs.[N].db_use_type
    string    Migration scenario.
    - migration: real-time migration
    - sync: real-time synchronization
    - cloudDataGuard: Real-Time DR
  jobs.[N].task_type
    string    Migration type.
    - FULL_TRANS (full)
    - FULL_INCR_TRANS (full + incremental)
    - INCR_TRANS Increment
  jobs.[N].children.[N].billing_tag
    boolean    Whether a field is billed.
  jobs.[N].children.[N].create_time
    string    Created.
  jobs.[N].children.[N].db_use_type
    string    Replication.
  jobs.[N].children.[N].description
    string    Task description.
  jobs.[N].children.[N].engine_type
    string    Engine type.
  jobs.[N].children.[N].error_msg
    string    Job failure cause.
  jobs.[N].children.[N].id
    string    Task ID.
  jobs.[N].children.[N].job_direction
    string    Migration direction.
  jobs.[N].children.[N].name
    string    Task name.
  jobs.[N].children.[N].net_type
    string    Network type.
  jobs.[N].children.[N].node_newFramework
    boolean    New framework.
  jobs.[N].children.[N].status
    string    Specifies the job status.
    - CREATING: The task is being created.
    - CREATE_FAILED: The creation fails.
    - CONFIGURATION: being configured
    - STARTJOBING: starting
    - WAITING_FOR_START: The task is waiting to be started.
    - START_JOB_FAILED: The startup fails.
    - PAUSING: suspended
    - FULL_TRANSFER_STARTED: full start (initialization in DR scenarios)
    - FULL_TRANSFER_FAILED: full failure (initialization failure in DR scenarios)
    - FULL_TRANSFER_COMPLETE: full completion. In the DR scenario, the initialization is complete.
    - INCRE_TRANSFER_STARTED: Incremental backup starts. In DR scenarios, the value is DR.
    - INCRE_TRANSFER_FAILED: The incremental backup fails. In the DR scenario, the DR is abnormal.
    - RELEASE_RESOURCE_STARTED: The task is being stopped.
    - RELEASE_RESOURCE_FAILED: Stop task failed.
    - RELEASE_RESOURCE_COMPLETE: The task is stopped.
    - REBUILD_NODE_STARTED: The fault is being rectified.
    - REBUILD_NODE_FAILED: The fault fails to be rectified.
    - CHANGE_JOB_STARTED: The task is being changed.
    - CHANGE_JOB_FAILED: Change task failed.
    - DELETED: The task is deleted.
    - CHILD_TRANSFER_STARTING: The subtask is being started.
    - CHILD_TRANSFER_STARTED: The subtask is being migrated.
    - CHILD_TRANSFER_COMPLETE: The subtask migration is complete.
    - CHILD_TRANSFER_FAILED: Failed to edit the subtask.
    - RELEASE_CHILD_TRANSFER_STARTED: The subtask is being edited.
    - RELEASE_CHILD_TRANSFER_COMPLETE: The subtask has been edited.
    - NODE_UPGRADE_START: The upgrade starts.
    - NODE_UPGRADE_COMPLETE: The upgrade is complete.
    - NODE_UPGRADE_FAILED: The upgrade fails.
  jobs.[N].children.[N].task_type
    string    Migration type.
  jobs.[N].children.[N].job_action.available_actions.[N]
    array<string>    The set of operation commands that can be executed for a task.
    The value can be:
    CREATE: indicates the operation command for creating a task.
    CHOOSE_OBJECT: indicates the operation command for selecting an object.
    PRE_CHECK: indicates the operation command for performing a pre-check.
    CHANGE_MODE: indicates the operation command for changing the task mode.
    FREE_RESOURCE: indicates the operation command for releasing resources.
    MODIFY_DB_CONFIG: indicates the operation command for modifying database configurations.
    RESET_DB_PWD: indicates the operation command for resetting the password of the source or destination database.
    MODIFY_CONFIGURATION: indicates the operation command for modifying task configurations.
    PAUSE: indicates the operation command for pausing a task.
    START: indicates the operation command for starting a task.
    CHANGE: indicates the operation command for modifying a task.
    RETRY: indicates the operation command for retrying a task.
    RESET: indicates the operation command for resetting a task.
    DELETE: indicates the operation command for deleting a task.
    QUERY_PRE_CHECK: indicates the operation command for querying the precheck result.
    SWITCH_OVER: indicates the operation command for performing a DR switchover.
    START_INCR: indicates the operation command for starting an incremental Cassandra task.
    MODIFY_TASK_NUMBER: indicates the operation command for modifying the number of Cassandra threads.
    CONTINUE_JOB: indicates the operation command for restarting a failed or stopped task from Oracle to GaussDB Distributed.
    STOP_JOB: indicates the operation command for stopping a task from Oracle to GaussDB Distributed.
    CONTINUE_CAPTURE: indicates the operation command for starting data capture for synchronization from Oracle to GaussDB Distributed.
    STOP_CAPTURE: indicates the operation command for stopping data capture for synchronization from Oracle to GaussDB Distributed.
    CONTINUE_APPLY: indicates the operation command for starting data replay for synchronization from Oracle to GaussDB Distributed.
    STOP_APPLY: indicates the operation command for stopping data replay for synchronization from Oracle to GaussDB Distributed.
    PAY_ORDER: indicates the operation command for paying a yearly/monthly order.
    UNSUBSCRIBE: indicates the operation command for unsubscribing from a yearly/monthly subscription.
    TO_PERIOD: indicates the operation command for changing the billing mode from pay-per-use to yearly/monthly.
    TO_RENEW: indicates the operation command for renewing a yearly/monthly subscription.
    ORDER_INFO: indicates the operation command for querying order details.
    CHANGE_FLAVOR: indicates the operation command for changing task specifications.
    CLONE: indicates the operation command for cloning a task.
  jobs.[N].children.[N].job_action.unavailable_actions.[N]
    array<string>    The set of operation commands that cannot be executed for a task.
    The value can be:
    CREATE: indicates the operation command for creating a task.
    CHOOSE_OBJECT: indicates the operation command for selecting an object.
    PRE_CHECK: indicates the operation command for performing a pre-check.
    CHANGE_MODE: indicates the operation command for changing the task mode.
    FREE_RESOURCE: indicates the operation command for releasing resources.
    MODIFY_DB_CONFIG: indicates the operation command for modifying database configurations.
    RESET_DB_PWD: indicates the operation command for resetting the password of the source or destination database.
    MODIFY_CONFIGURATION: indicates the operation command for modifying task configurations.
    PAUSE: indicates the operation command for pausing a task.
    START: indicates the operation command for starting a task.
    CHANGE: indicates the operation command for modifying a task.
    RETRY: indicates the operation command for retrying a task.
    RESET: indicates the operation command for resetting a task.
    DELETE: indicates the operation command for deleting a task.
    QUERY_PRE_CHECK: indicates the operation command for querying the precheck result.
    SWITCH_OVER: indicates the operation command for performing a DR switchover.
    START_INCR: indicates the operation command for starting an incremental Cassandra task.
    MODIFY_TASK_NUMBER: indicates the operation command for modifying the number of Cassandra threads.
    CONTINUE_JOB: indicates the operation command for restarting a failed or stopped task from Oracle to GaussDB Distributed.
    STOP_JOB: indicates the operation command for stopping a task from Oracle to GaussDB Distributed.
    CONTINUE_CAPTURE: indicates the operation command for starting data capture for synchronization from Oracle to GaussDB Distributed.
    STOP_CAPTURE: indicates the operation command for stopping data capture for synchronization from Oracle to GaussDB Distributed.
    CONTINUE_APPLY: indicates the operation command for starting data replay for synchronization from Oracle to GaussDB Distributed.
    STOP_APPLY: indicates the operation command for stopping data replay for synchronization from Oracle to GaussDB Distributed.
    PAY_ORDER: indicates the operation command for paying a yearly/monthly order.
    UNSUBSCRIBE: indicates the operation command for unsubscribing from a yearly/monthly subscription.
    TO_PERIOD: indicates the operation command for changing the billing mode from pay-per-use to yearly/monthly.
    TO_RENEW: indicates the operation command for renewing a yearly/monthly subscription.
    ORDER_INFO: indicates the operation command for querying order details.
    CHANGE_FLAVOR: indicates the operation command for changing task specifications.
    CLONE: indicates the operation command for cloning a task.
  jobs.[N].children.[N].job_action.current_action
    string    Example:
    SWITCH_OVER: indicates the operation command for performing a DR switchover.
    STOP_JOB: indicates the operation command for pausing a task.
  jobs.[N].node_newFramework
    boolean    Whether the framework is new.
  jobs.[N].job_action.available_actions.[N]
    array<string>    The set of operation commands that can be executed for a task.
    The value can be:
    CREATE: indicates the operation command for creating a task.
    CHOOSE_OBJECT: indicates the operation command for selecting an object.
    PRE_CHECK: indicates the operation command for performing a pre-check.
    CHANGE_MODE: indicates the operation command for changing the task mode.
    FREE_RESOURCE: indicates the operation command for releasing resources.
    MODIFY_DB_CONFIG: indicates the operation command for modifying database configurations.
    RESET_DB_PWD: indicates the operation command for resetting the password of the source or destination database.
    MODIFY_CONFIGURATION: indicates the operation command for modifying task configurations.
    PAUSE: indicates the operation command for pausing a task.
    START: indicates the operation command for starting a task.
    CHANGE: indicates the operation command for modifying a task.
    RETRY: indicates the operation command for retrying a task.
    RESET: indicates the operation command for resetting a task.
    DELETE: indicates the operation command for deleting a task.
    QUERY_PRE_CHECK: indicates the operation command for querying the precheck result.
    SWITCH_OVER: indicates the operation command for performing a DR switchover.
    START_INCR: indicates the operation command for starting an incremental Cassandra task.
    MODIFY_TASK_NUMBER: indicates the operation command for modifying the number of Cassandra threads.
    CONTINUE_JOB: indicates the operation command for restarting a failed or stopped task from Oracle to GaussDB Distributed.
    STOP_JOB: indicates the operation command for stopping a task from Oracle to GaussDB Distributed.
    CONTINUE_CAPTURE: indicates the operation command for starting data capture for synchronization from Oracle to GaussDB Distributed.
    STOP_CAPTURE: indicates the operation command for stopping data capture for synchronization from Oracle to GaussDB Distributed.
    CONTINUE_APPLY: indicates the operation command for starting data replay for synchronization from Oracle to GaussDB Distributed.
    STOP_APPLY: indicates the operation command for stopping data replay for synchronization from Oracle to GaussDB Distributed.
    PAY_ORDER: indicates the operation command for paying a yearly/monthly order.
    UNSUBSCRIBE: indicates the operation command for unsubscribing from a yearly/monthly subscription.
    TO_PERIOD: indicates the operation command for changing the billing mode from pay-per-use to yearly/monthly.
    TO_RENEW: indicates the operation command for renewing a yearly/monthly subscription.
    ORDER_INFO: indicates the operation command for querying order details.
    CHANGE_FLAVOR: indicates the operation command for changing task specifications.
    CLONE: indicates the operation command for cloning a task.
  jobs.[N].job_action.unavailable_actions.[N]
    array<string>    The set of operation commands that cannot be executed for a task.
    The value can be:
    CREATE: indicates the operation command for creating a task.
    CHOOSE_OBJECT: indicates the operation command for selecting an object.
    PRE_CHECK: indicates the operation command for performing a pre-check.
    CHANGE_MODE: indicates the operation command for changing the task mode.
    FREE_RESOURCE: indicates the operation command for releasing resources.
    MODIFY_DB_CONFIG: indicates the operation command for modifying database configurations.
    RESET_DB_PWD: indicates the operation command for resetting the password of the source or destination database.
    MODIFY_CONFIGURATION: indicates the operation command for modifying task configurations.
    PAUSE: indicates the operation command for pausing a task.
    START: indicates the operation command for starting a task.
    CHANGE: indicates the operation command for modifying a task.
    RETRY: indicates the operation command for retrying a task.
    RESET: indicates the operation command for resetting a task.
    DELETE: indicates the operation command for deleting a task.
    QUERY_PRE_CHECK: indicates the operation command for querying the precheck result.
    SWITCH_OVER: indicates the operation command for performing a DR switchover.
    START_INCR: indicates the operation command for starting an incremental Cassandra task.
    MODIFY_TASK_NUMBER: indicates the operation command for modifying the number of Cassandra threads.
    CONTINUE_JOB: indicates the operation command for restarting a failed or stopped task from Oracle to GaussDB Distributed.
    STOP_JOB: indicates the operation command for stopping a task from Oracle to GaussDB Distributed.
    CONTINUE_CAPTURE: indicates the operation command for starting data capture for synchronization from Oracle to GaussDB Distributed.
    STOP_CAPTURE: indicates the operation command for stopping data capture for synchronization from Oracle to GaussDB Distributed.
    CONTINUE_APPLY: indicates the operation command for starting data replay for synchronization from Oracle to GaussDB Distributed.
    STOP_APPLY: indicates the operation command for stopping data replay for synchronization from Oracle to GaussDB Distributed.
    PAY_ORDER: indicates the operation command for paying a yearly/monthly order.
    UNSUBSCRIBE: indicates the operation command for unsubscribing from a yearly/monthly subscription.
    TO_PERIOD: indicates the operation command for changing the billing mode from pay-per-use to yearly/monthly.
    TO_RENEW: indicates the operation command for renewing a yearly/monthly subscription.
    ORDER_INFO: indicates the operation command for querying order details.
    CHANGE_FLAVOR: indicates the operation command for changing task specifications.
    CLONE: indicates the operation command for cloning a task.
  jobs.[N].job_action.current_action
    string    Example:
    SWITCH_OVER: indicates the operation command for performing a DR switchover.
    STOP_JOB: indicates the operation command for pausing a task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
    {
      "billing_tag": false,
      "create_time": "2020-12-21 10:57:49",
      "db_use_type": "migration",
      "description": "",
      "engine_type": "mysql",
      "error_msg": "service LOGMANAGER failed, cause by: Unable to connect to DBMS: url=jdbc:mysql://172.22.74.56:3306?useUnicode=true\u0026allowLoadLocalInfile=false\u0026characterEncoding=UTF-8\u0026connectTimeout=5000\u0026useSSL=false\u0026allowPublicKeyRetrieval=true\u0026verifyServerCertificate=false\u0026serverTimezone=UTC user=root",
      "id": "24834eb6-be30-464e-a299-f7aa730jb101",
      "job_action": {
        "available_actions": [
          "CREATE",
          "CHOOSE_OBJECT",
          "PRE_CHECK",
          "CHANGE_MODE",
          "FREE_RESOURCE",
          "MODIFY_DB_CONFIG",
          "RESET_DB_PWD",
          "MODIFY_CONFIGURATION",
          "PAUSE",
          "RETRY",
          "RESET"
        ],
        "unavailable_actions": [
          "START",
          "CHANGE",
          "DELETE",
          "QUERY_PRE_CHECK",
          "SWITCH_OVER",
          "MODIFY_SPECIFICATION_ID",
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
          "CHANGE_FLAVOR",
          "CLONE"
        ]
      },
      "job_direction": "up",
      "name": "DRS-3999-lws",
      "net_type": "eip",
      "node_newFramework": false,
      "status": "INCRE_TRANSFER_FAILED",
      "task_type": "FULL_INCR_TRANS"
    },
    {
      "billing_tag": false,
      "create_time": "2020-12-19 16:23:24",
      "db_use_type": "migration",
      "description": "",
      "engine_type": "mysql",
      "id": "140b5236-88ad-43c8-811c-1268453jb101",
      "job_action": {
        "available_actions": [
          "CREATE",
          "START",
          "CHANGE",
          "CHOOSE_OBJECT",
          "PRE_CHECK",
          "CHANGE_MODE",
          "FREE_RESOURCE",
          "MODIFY_DB_CONFIG",
          "API_CONFIGURATION_ACTION"
        ],
        "unavailable_actions": [
          "RETRY",
          "RESET",
          "DELETE",
          "QUERY_PRE_CHECK",
          "SWITCH_OVER",
          "MODIFY_SPECIFICATION_ID",
          "RESET_DB_PWD",
          "MODIFY_CONFIGURATION",
          "PAUSE",
          "JUMP_RETRY",
          "START_INCR",
          "MODIFY_TASK_NUMBER",
          "CONTINUE_JOB",
          "STOP_JOB",
          "CONTINUE_CAPTURE",
          "STOP_CAPTURE",
          "CONTINUE_APPLY",
          "STOP_APPLY",
          "PAY_ORDER",
          "UNSUBSCRIBE",
          "TO_PERIOD",
          "TO_RENEW",
          "ORDER_INFO",
          "CHANGE_FLAVOR",
          "CLONE"
        ]
      },
      "job_direction": "up",
      "name": "DRS-0042",
      "net_type": "eip",
      "node_newFramework": false,
      "status": "CONFIGURATION",
      "task_type": "FULL_INCR_TRANS"
    },
    {
      "billing_tag": false,
      "create_time": "2020-12-18 10:48:11",
      "db_use_type": "migration",
      "description": "",
      "engine_type": "mysql",
      "id": "7f8e6f74-72d2-4ddd-bb8f-6c41397jb101",
      "job_action": {
        "available_actions": [
          "CREATE",
          "DELETE",
          "PRE_CHECK",
          "CHANGE_MODE",
          "MODIFY_DB_CONFIG",
          "CLONE"
        ],
        "unavailable_actions": [
          "FREE_RESOURCE",
          "START",
          "CHANGE",
          "CHOOSE_OBJECT",
          "RETRY",
          "RESET",
          "QUERY_PRE_CHECK",
          "SWITCH_OVER",
          "MODIFY_SPECIFICATION_ID",
          "RESET_DB_PWD",
          "MODIFY_CONFIGURATION",
          "PAUSE",
          "JUMP_RETRY",
          "START_INCR",
          "MODIFY_TASK_NUMBER",
          "CONTINUE_JOB",
          "STOP_JOB",
          "CONTINUE_CAPTURE",
          "STOP_CAPTURE",
          "CONTINUE_APPLY",
          "STOP_APPLY",
          "PAY_ORDER",
          "UNSUBSCRIBE",
          "TO_PERIOD",
          "TO_RENEW",
          "ORDER_INFO",
          "CHANGE_FLAVOR"
        ]
      },
      "job_direction": "non-dbs",
      "name": "DRS-0796",
      "net_type": "eip",
      "node_newFramework": false,
      "status": "RELEASE_RESOURCE_COMPLETE",
      "task_type": "FULL_INCR_TRANS"
    },
    {
      "billing_tag": true,
      "create_time": "2020-12-15 15:43:02",
      "db_use_type": "migration",
      "description": "[using] api test 21. This API is used to configure the source or destination database information. Call this API before selecting a table.2. If the description of the task in the configuration is modified successfully, the message \"202 success\" is returned.3. If the description of an incremental task failed to be modified, the message \"202 failed DRS.M01504\" is returned.Another operation is being performed on the migration task or the migration task is abnormal. Try again later./",
      "engine_type": "mysql",
      "id": "14d88eeb-ee7e-4d30-a46e-a5ec8eajb101",
      "job_action": {
        "available_actions": [
          "CREATE",
          "CHOOSE_OBJECT",
          "PRE_CHECK",
          "CHANGE_MODE",
          "FREE_RESOURCE",
          "MODIFY_DB_CONFIG",
          "RESET_DB_PWD",
          "MODIFY_CONFIGURATION",
          "PAUSE"
        ],
        "unavailable_actions": [
          "START",
          "RETRY",
          "RESET",
          "CHANGE",
          "DELETE",
          "QUERY_PRE_CHECK",
          "SWITCH_OVER",
          "MODIFY_SPECIFICATION_ID",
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
          "CHANGE_FLAVOR",
          "CLONE"
        ]
      },
      "job_direction": "down",
      "name": "masj-mysql_migration_down-1",
      "net_type": "eip",
      "node_newFramework": false,
      "status": "INCRE_TRANSFER_STARTED",
      "task_type": "FULL_INCR_TRANS"
    },
    {
      "billing_tag": false,
      "create_time": "2020-12-14 21:39:07",
      "db_use_type": "migration",
      "description": "[using] api test 21. This API is used to configure the source or destination database information. Call this API before selecting a table.2. If the description of the task in the configuration is modified successfully, the message \"202 success\" is returned.3. If the description of an incremental task failed to be modified, the message \"202 failed DRS.M01504\" is returned.Another operation is being performed on the migration task or the migration task is abnormal. Try again later./",
      "engine_type": "mysql",
      "id": "d54691d2-f105-434d-a75d-809b017jb101",
      "job_action": {
        "available_actions": [
          "CREATE",
          "START",
          "CHANGE",
          "CHOOSE_OBJECT",
          "PRE_CHECK",
          "CHANGE_MODE",
          "FREE_RESOURCE",
          "MODIFY_DB_CONFIG",
          "API_CONFIGURATION_ACTION"
        ],
        "unavailable_actions": [
          "RETRY",
          "RESET",
          "DELETE",
          "QUERY_PRE_CHECK",
          "SWITCH_OVER",
          "MODIFY_SPECIFICATION_ID",
          "RESET_DB_PWD",
          "MODIFY_CONFIGURATION",
          "PAUSE",
          "JUMP_RETRY",
          "START_INCR",
          "MODIFY_TASK_NUMBER",
          "CONTINUE_JOB",
          "STOP_JOB",
          "CONTINUE_CAPTURE",
          "STOP_CAPTURE",
          "CONTINUE_APPLY",
          "STOP_APPLY",
          "PAY_ORDER",
          "UNSUBSCRIBE",
          "TO_PERIOD",
          "TO_RENEW",
          "ORDER_INFO",
          "CHANGE_FLAVOR",
          "CLONE"
        ]
      },
      "job_direction": "down",
      "name": "masj-2-mysql_migration_down",
      "net_type": "eip",
      "node_newFramework": false,
      "status": "CONFIGURATION",
      "task_type": "FULL_INCR_TRANS"
    }
  ],
  "total_record": 7
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
