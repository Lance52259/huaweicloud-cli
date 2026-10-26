# ListTasks

After the target server is configured for a source server, SMS automatically creates a migration task. This API is used to list all your migration tasks.

- Service: SMS (SMS)
- API Version: v3
- Request: `GET /v3/tasks`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --enterprise_project_id
    optional    string    query    The ID of the enterprise project to be queried.
  --id
    optional    string    query    The task ID.
  --limit
    optional    integer    query    The number of tasks recorded on each page.
  --name
    optional    string    query    The task name.
  --offset
    optional    integer    query    The offset.
  --source_server_id
    optional    string    query    The source server ID.
  --state
    optional    string    query    The migration task status.
    **READY**: indicates that the migration task is ready for execution.
    **RUNNING**: indicates that the migration task is being executed.
    **SYNCING**: indicates that the incremental data is being synchronized.
    **MIGRATE_SUCCESS**: indicates that the migration succeeds.
    **MIGRATE_FAIL**: indicates that the migration fails.
    **ABORTING**: The migration task is being stopped.
    **ABORT**: The migration task is stopped.
    **DELETING**: indicates that the task is being deleted.
    **SYNC_F_ROLLBACKING**: indicates that the synchronization fails and the task is being rolled back.
    **SYNC_F_ROLLBACK_SUCCESS**: indicates that the synchronization fails and the rollback is successful.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMS ListTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMS ListTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "enterprise_project_id": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "source_server_id": "value",
    "state": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMS ListTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    The number of tasks that meet the search criteria, which is not affected by pagination.
  tasks.[N].id
    string    The migration task ID.
  tasks.[N].name
    string    The task name, which is defined by the user.
  tasks.[N].type
    string    The task type. This parameter is mandatory for creating a task and optional for updating a task.
    **MIGRATE_FILE**
    **MIGRATE_BLOCK**
  tasks.[N].os_type
    string    The OS type, which can be Windows or Linux. This parameter is mandatory for creating a task and optional for updating a task.
  tasks.[N].state
    string    The migration task status.
    **READY**
    **RUNNING**
    **SYNCING**
    **MIGRATE_SUCCESS**
    **SYNC_SUCCESS**
    **MIGRATE_FAIL**
    **SYNC_FAIL**
    **ABORTING**
    **ABORT**
    **SKIPPING**
    **DELETING**
    **RESETING**
  tasks.[N].estimate_complete_time
    integer    The estimated completion time.
  tasks.[N].create_date
    integer    The task creation time.
  tasks.[N].priority
    integer    The migration process priority.
    **0**: low
    **1**: standard
    **2**: high
  tasks.[N].speed_limit
    integer    The migration rate limit.
  tasks.[N].migrate_speed
    number    The migration rate, in Mbit/s.
  tasks.[N].compress_rate
    number    The compression rate.
  tasks.[N].start_target_server
    boolean    Indicates whether the target server is started after the migration is complete.
    **true**: yes
    **false**: no
  tasks.[N].error_json
    string    The error message.
  tasks.[N].total_time
    integer    The task duration.
  tasks.[N].migration_ip
    string    The IP address of the target server.
    If you use a public network for migration, enter the EIP bound to the target server.
    If you use a private line for migration, enter a private IP address of the target server.
  tasks.[N].sub_tasks.[N].id
    integer    The subtask ID.
  tasks.[N].sub_tasks.[N].name
    string    The subtask name.
  tasks.[N].sub_tasks.[N].progress
    integer    The progress of the subtask. The value is an integer ranging from 0 to 100.
  tasks.[N].sub_tasks.[N].start_date
    integer    The start time of the subtask.
  tasks.[N].sub_tasks.[N].end_date
    integer    The end time of the subtask. If the subtask is not complete, this parameter is left blank.
  tasks.[N].sub_tasks.[N].process_trace
    string    The detailed progress of the migration or synchronization.
  tasks.[N].source_server.id
    string    The ID of the source server in the SMS database.
  tasks.[N].source_server.ip
    string    The IP address of the source server. This parameter is mandatory for source server registration and optional for source server updates.
  tasks.[N].source_server.name
    string    The source server name in SMS.
  tasks.[N].source_server.os_type
    string    The OS type of the source server, which can be Windows or Linux. This parameter is mandatory for source server registration and optional for source server updates.
  tasks.[N].source_server.os_version
    string    The OS version. This parameter is mandatory for registration and optional for updates.
  tasks.[N].source_server.oem_system
    boolean    Indicates whether the OS is an OEM OS (Windows).
  tasks.[N].source_server.state
    string    The source server status.
    **unavailable** (The source server fails the environment check.)
    **waiting**
    **initialize**
    **replicate**
    **syncing**
    **stopping**
    **stopped**
    **skipping**
    **deleting**
    **clearing** (clearing snapshot resources)
    **cleared** (snapshot resources cleared)
    **clearfailed** (snapshot resource clearing failed)
    **premigready** (migration drill ready)
    **premiged** (migration drill completed)
    **premigfailed** (migration drill failed)
    **cloning**
    **cutovering** (target server being launched)
    **finished** (target server launched)
    **error**
  tasks.[N].enterprise_project_id
    string    The migration project ID.
  tasks.[N].target_server.id
    string    The ID of the target server in the SMS database.
  tasks.[N].target_server.vm_id
    string    The ID of the target server.
  tasks.[N].target_server.name
    string    The name of the target server.
  tasks.[N].target_server.ip
    string    The IP address of the target server.
  tasks.[N].target_server.os_type
    string    The OS type of the target server.
    **WINDOWS**: Windows system
    **LINUX**: Linux system
  tasks.[N].target_server.os_version
    string    The OS version.
  tasks.[N].log_collect_status
    string    The log collection status.
    **INIT** (ready)
    **UPLOADING**
    **UPLOAD_FAIL**
    **UPLOADED**
  tasks.[N].clone_server.vm_id
    string    The ID of the cloned server.
  tasks.[N].clone_server.name
    string    The name of the cloned server.
  tasks.[N].syncing
    boolean    Indicates whether synchronization is enabled.
  tasks.[N].network_check_info.domain_connectivity
    boolean    The connectivity to domain names.
  tasks.[N].network_check_info.destination_connectivity
    boolean    The connectivity to the target server.
  tasks.[N].network_check_info.network_delay
    number    Network latency (ms).
  tasks.[N].network_check_info.network_jitter
    number    Network jitter (ms).
  tasks.[N].network_check_info.migration_speed
    number    Bandwidth (Mbit/s).
  tasks.[N].network_check_info.loss_percentage
    number    Packet loss rate (%).
  tasks.[N].network_check_info.cpu_usage
    number    CPU usage (%).
  tasks.[N].network_check_info.mem_usage
    number    Memory usage (%).
  tasks.[N].network_check_info.evaluation_result
    string    The network evaluation result.
  tasks.[N].special_config.[N].config_key
    string    The advanced migration options to be configured.
    **MIGRATE_EXCLUDE_DIR**: indicates the directories to be excluded from the migration.
    **SYNC_EXCLUDE_DIR**: indicates the directories to be excluded from the synchronization.
    **ONLY_SYNC_DIR**: indicates the directories to be included in the synchronization.
    **CONSISTENCY_DIR**: indicates the directories for consistency verification.
    **CONSISTENCY_DIR_ILLEGAL**: indicates illegal directories found after consistency verification.
    **LINUX_BLOCK_COMPRESS_THREAD_NUM**: indicates the number of compression threads for Linux block-level migration.
    **MIGRATE_DST_IP**: indicates the target IP address used for the migration.
    **LINUX_BLOCK_CACHE_SIZE**: indicates the cache size for Linux block-level migration.
    **LINUX_CPU_LIMIT**: indicates the CPU limit for Linux migration.
    **LINUX_MEM_LIMIT**: indicates the memory limit for Linux migration.
    **LINUX_IO_LIMIT**: indicates the I/O limit for Linux migration.
    **NUM_PROCESS_MIGRATE**: indicates the number of migration processes.
    **NUM_PROCESS_SYNC**: indicates the number of synchronization processes.
    **CONSISTENCY_RECHECK**: indicates the re-verification of inconsistencies found.
    **CONSISTENCY_MODE**: indicates the consistency verification mode.
    **DYNAMIC_PORT**: indicates a dynamic port.
    **INSTALL_PWD_AGENT**: indicates whether to install the password reset plug-in. The value **true** indicates that the plug-in will be installed. The default value is **true**.
  tasks.[N].special_config.[N].config_value
    string    The value specified for the advanced migration option. It is stored in the database and parsed on the Agent.
  tasks.[N].special_config.[N].config_status
    string    The reserved field that describes the configuration status.
  tasks.[N].total_cpu_usage
    number    The CPU usage of the server, in percentage.
  tasks.[N].agent_cpu_usage
    number    The CPU usage of the Agent, in percentage.
  tasks.[N].total_mem_usage
    number    The memory usage of the server, in MB.
  tasks.[N].agent_mem_usage
    number    The memory usage of the Agent, in MB.
  tasks.[N].total_disk_io
    number    The disk I/O of the server, in Mbit/s.
  tasks.[N].agent_disk_io
    number    The disk I/O of the Agent, in Mbit/s.
  tasks.[N].need_migration_test
    boolean    Indicates whether migration drilling is enabled.
  tasks.[N].subtask_info
    string    The current subtask and progress.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 3,
  "tasks": [
    {
      "create_date": 1585139506000,
      "error_json": "",
      "estimate_complete_time": null,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "log_collect_status": "INIT",
      "migrate_speed": 0,
      "migration_ip": "",
      "name": "sms_task_lxxxx11",
      "os_type": "LINUX",
      "priority": 1,
      "source_server": {
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "ip": "192.168.*.107",
        "name": "xxx-linux-1",
        "oem_system": false,
        "os_type": "LINUX",
        "os_version": "CENTOS_7_6_64BIT",
        "state": "AVAILABLE"
      },
      "speed_limit": 0,
      "start_target_server": true,
      "state": "MIGRATE_SUCCESS",
      "target_server": {
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "ip": null,
        "name": "",
        "os_type": "LINUX",
        "os_version": null,
        "vm_id": ""
      },
      "total_time": 3878000,
      "type": "MIGRATE_FILE"
    },
    {
      "create_date": 1585138569000,
      "error_json": "",
      "estimate_complete_time": null,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "log_collect_status": "INIT",
      "migrate_speed": 0,
      "migration_ip": "",
      "name": "sms_task_xxx22",
      "os_type": "WINDOWS",
      "priority": 1,
      "source_server": {
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "ip": "192.168.*.245",
        "name": "xxx-windows-2",
        "oem_system": false,
        "os_type": "WINDOWS",
        "os_version": "WINDOWS2012_R2_64BIT",
        "state": "AVAILABLE"
      },
      "speed_limit": 0,
      "start_target_server": true,
      "state": "MIGRATE_SUCCESS",
      "target_server": {
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "ip": null,
        "name": "",
        "os_type": "WINDOWS",
        "os_version": "WINDOWS2012_R2_64BIT",
        "vm_id": ""
      },
      "total_time": 10824000,
      "type": "MIGRATE_BLOCK"
    },
    {
      "create_date": 1566130392000,
      "error_json": "",
      "estimate_complete_time": null,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "log_collect_status": "INIT",
      "migrate_speed": 0,
      "migration_ip": "192.168.1.201",
      "name": "sms_task_leddesktop",
      "os_type": "WINDOWS",
      "priority": 1,
      "source_server": null,
      "speed_limit": 200,
      "start_target_server": true,
      "state": "MIGRATE_SUCCESS",
      "target_server": {
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "ip": null,
        "name": "xxx-sms-target",
        "os_type": "WINDOWS",
        "os_version": "WINDOWS2008_R2_64BIT",
        "vm_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001"
      },
      "total_time": 882000,
      "type": "MIGRATE_BLOCK"
    }
  ]
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "SMS.9004",
      "error_msg": "You do not have permission to perform action XXX on resource XXX."
    }
  ],
  "encoded_authorization_message": "XXXXXX",
  "error_code": "SMS.9004",
  "error_msg": "The current account does not have the permission to execute policy. You do not have permission to perform action XXX on resource XXX.",
  "error_param": [
    "You do not have permission to perform action XXX on resource XXX."
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
