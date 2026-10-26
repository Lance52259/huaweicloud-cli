# ListJobs

This API is used to query tenant tasks by enterprise project, engine type, network type, task status, task name, or task ID.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_type
    required    string    query    Task scenario. The value can be:
    - **migration**: real-time migration.
    - **sync**: real-time synchronization.
    - **cloudDataGuard**: real-time disaster recovery.
  --engine_type
    optional    string    query    Engine type. The value can be:
    - oracle-to-gaussdbv5: Data synchronization from Oracle to GaussDB Distributed.
    - redis-to-gaussredis: Data migration from Redis to GeminiDB Redis.
    - rediscluster-to-gaussredis: Data migration from cluster Redis to GeminiDB Redis.
  --enterprise_project_id
    optional    string    query    Enterprise project ID. Default value: "", indicating that all enterprise project tasks are queried.
  --instance_ids
    optional    array<string>    query    List of database instance IDs. A maximum of 10 IDs are supported.
  --instance_ip
    optional    string    query    DB instance IP address.
  --limit
    optional    integer    query    Maximum number of records that can be returned.
  --name
    optional    string    query    Task ID or name.
  --net_type
    optional    string    query    Network type. The value can be:
    - eip: public network.
    - vpc: VPC network.
    - vpn: VPN and Direct Connect.
  --offset
    optional    integer    query    Offset. The records after this offset will be queried.
  --sort_dir
    optional    string    query    Result sorting order. The value can be **desc** (descending order) or **asc** (ascending order). The default value is **desc**.
  --sort_key
    optional    string    query    The keyword based on which the returned results are sorted. The default value is **create_time**.
  --status
    optional    string    query    Task status. The value can be one of the following:- **CREATING**: The task is being created.- **CREATE_FAILED**: The task creation fails.- **CONFIGURATION**: The task is being configured.- **STARTJOBING**: The task is being started.- **WAITING_FOR_START**: The task is waiting to be started.- **START_JOB_FAILED**: The task fails to be started.- **FULL_TRANSFER_STARTED**: Full migration is in progress. Task initialization is in progress in the DR scenario.- **FULL_TRANSFER_FAILED**: Full migration fails. Task initialization fails in the DR scenario.- **FULL_TRANSFER_COMPLETE**: Full migration is complete. Task initialization is complete in the DR scenario.- **INCRE_TRANSFER_STARTED**: Incremental migration is in progress. Disaster recovery is in progress in the DR scenario.- **INCRE_TRANSFER_FAILED**: Incremental migration fails. An exception occurs in the DR scenario.- **RELEASE_RESOURCE_STARTED**: The task is being stopped.- **RELEASE_RESOURCE_FAILED**: The task fails to be stopped.- **RELEASE_RESOURCE_COMPLETE**: The task is stopped.- **CHANGE_JOB_STARTED**: The task is being changed.- **CHANGE_JOB_FAILED**: The task fails to be changed.- **CHILD_TRANSFER_STARTING**: The subtask is being started.- **CHILD_TRANSFER_STARTED**: The subtask is being migrated.- **CHILD_TRANSFER_COMPLETE**: The subtask migration is complete.- **CHILD_TRANSFER_FAILED**: The subtask fails to be migrated.- **RELEASE_CHILD_TRANSFER_STARTED**: The subtask is being stopped.- **RELEASE_CHILD_TRANSFER_COMPLETE**: The subtask is complete.You can query an abnormal task separately or query all abnormal tasks in the following states:CREATE_FAILED,START_JOB_FAILED,FULL_TRANSFER_FAILED,INCRE_TRANSFER_FAILED,RELEASE_RESOURCE_FAILED,CHANGE_JOB_FAILED,CHILD_TRANSFER_FAILED
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ListJobs/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ListJobs/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "engine_type": "value",
    "enterprise_project_id": "value",
    "instance_ids": [
      "value1"
    ],
    "instance_ip": "value",
    "job_type": "value",
    "limit": 1,
    "name": "value",
    "net_type": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ListJobs/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of items in the list, which is irrelevant to pagination.
  jobs.[N].id
    string    Task ID.
  jobs.[N].name
    string    Task name.
  jobs.[N].status
    string    Task status. The value can be:
    - **CREATING**: The task is being created.
    - **CREATE_FAILED**: The task creation fails.
    - **CONFIGURATION**: The task is being configured.
    - **STARTJOBING**: The task is being started.
    - **WAITING_FOR_START**: The task is waiting to be started.
    - **START_JOB_FAILED**: The task fails to be started.
    - **FULL_TRANSFER_STARTED**: Full migration is in progress. Task initialization is in progress in the DR scenario.
    - **FULL_TRANSFER_FAILED**: Full migration fails. Task initialization fails in the DR scenario.
    - **FULL_TRANSFER_COMPLETE**: Full migration is complete. Task initialization is complete in the DR scenario.
    - **INCRE_TRANSFER_STARTED**: Incremental migration is in progress. Disaster recovery is in progress in the DR scenario.
    - **INCRE_TRANSFER_FAILED**: Incremental migration fails. An exception occurs in the DR scenario.
    - **RELEASE_RESOURCE_STARTED**: The task is being stopped.
    - **RELEASE_RESOURCE_FAILED**: The task fails to be stopped.
    - **RELEASE_RESOURCE_COMPLETE**: The task is stopped.
    - **CHANGE_JOB_STARTED**: The task is being changed.
    - **CHANGE_JOB_FAILED**: The task fails to be changed.
    - **CHILD_TRANSFER_STARTING**: The subtask is being started.
    - **CHILD_TRANSFER_STARTED**: The subtask is being migrated.
    - **CHILD_TRANSFER_COMPLETE**: The subtask migration is complete.
    - **CHILD_TRANSFER_FAILED**: The subtask fails to be migrated.
    - **RELEASE_CHILD_TRANSFER_STARTED**: The subtask is being stopped.
    - **RELEASE_CHILD_TRANSFER_COMPLETE**: The subtask is complete.
  jobs.[N].description
    string    Task description.
  jobs.[N].create_time
    string    Task creation time.
  jobs.[N].engine_type
    string    Engine type. The value can be:
    - oracle-to-gaussdbv5: Data synchronization from Oracle to GaussDB Distributed.
    - redis-to-gaussredis: Data migration from Redis to GeminiDB Redis.
    - rediscluster-to-gaussredis: Data migration from cluster Redis to GeminiDB Redis.
  jobs.[N].net_type
    string    Network type. The value can be:
    - eip: public network.
    - vpc: VPC network. The VPC network is not available in DR scenarios.
    - vpn: VPN and Direct Connect.
  jobs.[N].charging_mode
    string    Billing mode. The value can be:
    - period: yearly/monthly billing.
    - on_demand: pay-per-use billing.
  jobs.[N].billing_tag
    boolean    Whether to support billing.
  jobs.[N].job_direction
    string    Task direction. The value can be:
    - **up**: to-the-cloud scenarios and DR scenarios where the current cloud is the standby.
    - **down**: out-of-cloud scenarios and DR scenarios where the current cloud is the active.
    - **non-dbs**: self-built databases.
  jobs.[N].job_type
    string    Task scenario. The value can be:
    - **migration**: real-time migration.
    - **sync**: real-time synchronization.
    - **cloudDataGuard**: real-time disaster recovery.
  jobs.[N].task_type
    string    Task mode. The value can be:
    - **FULL_TRANS**: full migration.
    - **FULL_INCR_TRANS**: full+incremental migration.
    - **INCR_TRANS**: incremental migration.
  jobs.[N].enterprise_project_id
    string    Enterprise project ID.
  jobs.[N].job_mode
    string    Task mode. The value can be:
    - single: single task.
    - sync_child: synchronization subtask.
    - multi_to_single: many-to-one task.
  jobs.[N].job_mode_role
    string    Task role. The value can be:
    - parent: parent task.
    - child: child task.
    - master: primary task.
    - slave: standby task.
  jobs.[N].is_multi_az
    boolean    Whether the task is a cross-AZ task.
  jobs.[N].node_role
    string    Task node role.
  jobs.[N].node_new_framework
    boolean    Whether the framework is new.
  jobs.[N].job_action.available_actions.[N]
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
  jobs.[N].job_action.unavailable_actions.[N]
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
  jobs.[N].job_action.current_action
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
  jobs.[N].children.[N].id
    string    Task ID.
  jobs.[N].children.[N].name
    string    Task name.
  jobs.[N].children.[N].status
    string    Task status. The value can be:
    - **CREATING**: The task is being created.
    - **CREATE_FAILED**: The task creation fails.
    - **CONFIGURATION**: The task is being configured.
    - **STARTJOBING**: The task is being started.
    - **WAITING_FOR_START**: The task is waiting to be started.
    - **START_JOB_FAILED**: The task fails to be started.
    - **FULL_TRANSFER_STARTED**: Full migration is in progress. Task initialization is in progress in the DR scenario.
    - **FULL_TRANSFER_FAILED**: Full migration fails. Task initialization fails in the DR scenario.
    - **FULL_TRANSFER_COMPLETE**: Full migration is complete. Task initialization is complete in the DR scenario.
    - **INCRE_TRANSFER_STARTED**: Incremental migration is in progress. Disaster recovery is in progress in the DR scenario.
    - **INCRE_TRANSFER_FAILED**: Incremental migration fails. An exception occurs in the DR scenario.
    - **RELEASE_RESOURCE_STARTED**: The task is being stopped.
    - **RELEASE_RESOURCE_FAILED**: The task fails to be stopped.
    - **RELEASE_RESOURCE_COMPLETE**: The task is stopped.
    - **CHANGE_JOB_STARTED**: The task is being changed.
    - **CHANGE_JOB_FAILED**: The task fails to be changed.
    - **CHILD_TRANSFER_STARTING**: The subtask is being started.
    - **CHILD_TRANSFER_STARTED**: The subtask is being migrated.
    - **CHILD_TRANSFER_COMPLETE**: The subtask migration is complete.
    - **CHILD_TRANSFER_FAILED**: The subtask fails to be migrated.
    - **RELEASE_CHILD_TRANSFER_STARTED**: The subtask is being stopped.
    - **RELEASE_CHILD_TRANSFER_COMPLETE**: The subtask is complete.
  jobs.[N].children.[N].description
    string    Task description.
  jobs.[N].children.[N].create_time
    string    Task creation time.
  jobs.[N].children.[N].engine_type
    string    Engine type. The value can be:
    - oracle-to-gaussdbv5: Data synchronization from Oracle to GaussDB Distributed.
    - redis-to-gaussredis: Data migration from Redis to GeminiDB Redis.
    - rediscluster-to-gaussredis: Data migration from cluster Redis to GeminiDB Redis.
  jobs.[N].children.[N].net_type
    string    Network type. The value can be:
    - eip: public network.
    - vpc: VPC network. The VPC network is not available in DR scenarios.
    - vpn: VPN and Direct Connect.
  jobs.[N].children.[N].charging_mode
    string    Billing mode. The value can be:
    - period: yearly/monthly billing.
    - on_demand: pay-per-use billing.
  jobs.[N].children.[N].billing_tag
    boolean    Whether to support billing.
  jobs.[N].children.[N].job_direction
    string    Task direction. The value can be:
    - **up**: to-the-cloud scenarios and DR scenarios where the current cloud is the standby.
    - **down**: out-of-cloud scenarios and DR scenarios where the current cloud is the active.
    - **non-dbs**: self-built databases.
  jobs.[N].children.[N].job_type
    string    Task scenario. The value can be:
    - **migration**: real-time migration.
    - **sync**: real-time synchronization.
    - **cloudDataGuard**: real-time disaster recovery.
  jobs.[N].children.[N].task_type
    string    Task mode. The value can be:
    - **FULL_TRANS**: full migration.
    - **FULL_INCR_TRANS**: full+incremental migration.
    - **INCR_TRANS**: incremental migration.
  jobs.[N].children.[N].enterprise_project_id
    string    Enterprise project ID.
  jobs.[N].children.[N].job_mode
    string    Task mode. The value can be:
    - single: single task.
    - sync_child: synchronization subtask.
    - multi_to_single: many-to-one task.
  jobs.[N].children.[N].job_mode_role
    string    Task role. The value can be:
    - parent: parent task.
    - child: child task.
    - master: primary task.
    - slave: standby task.
  jobs.[N].children.[N].is_multi_az
    boolean    Whether the task is a cross-AZ task.
  jobs.[N].children.[N].node_role
    string    Task node role.
  jobs.[N].children.[N].node_new_framework
    boolean    Whether the framework is new.
  jobs.[N].children.[N].job_action.available_actions.[N]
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
  jobs.[N].children.[N].job_action.unavailable_actions.[N]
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
  jobs.[N].children.[N].job_action.current_action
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
  "jobs": [
    {
      "create_time": "2022-11-07T16:15:18Z",
      "engine_type": "oracle-to-gaussdbv5",
      "id": "c7debc9c-8e09-4a5d-8dd6-cc44f78jb20r",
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
      "job_direction": "up",
      "name": "DRS-1234",
      "status": "CONFIGURATION",
      "task_type": "FULL_INCR_TRANS"
    }
  ],
  "total_count": 1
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
