# ShowTask

This API is used to query a migration task with a specified ID.

- Service: SMS (SMS)
- API Version: v3
- Request: `GET /v3/tasks/{{task_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --task_id
    required    string    path    The migration task ID.
```

## Examples

```bash
hcloud SMS ShowTask --cli-profile=profileName --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    The task name, which is defined by the user.
  type
    string    The task type. This parameter is mandatory for creating a task and optional for updating a task.
    **MIGRATE_FILE**
    **MIGRATE_BLOCK**
  os_type
    string    The OS type, which can be Windows or Linux. This parameter is mandatory for creating a task and optional for updating a task.
  id
    string    The migration task ID.
  priority
    integer    The migration process priority.
    
    **0**: low
    
    **1**: standard (default)
    
    **2**: high
  speed_limit
    integer    The migration rate limit.
  region_id
    string    The ID of the region where the target server is located.
  start_target_server
    boolean    Indicates whether the target server is started after the migration is complete.
    
    **true**: yes
    
    **false**: no
  enterprise_project_id
    string    Enterprise project ID.
  migration_ip
    string    The IP address of the target server.
    
    If you use a public network for migration, enter the EIP bound to the target server.
    
    If you use a private line for migration, enter a private IP address of the target server.
  region_name
    string    The name of the region where the target server is located.
  project_name
    string    The name of the project to which the target server belongs.
  project_id
    string    The ID of the project to which the target server belongs.
  vm_template_id
    string    The template ID.
  source_server.id
    string    The ID of the source server in the SMS database.
  source_server.ip
    string    The IP address of the source server. This parameter is mandatory for source server registration and optional for source server updates.
  source_server.name
    string    The source server name in SMS.
  source_server.os_type
    string    The OS type of the source server, which can be Windows or Linux. This parameter is mandatory for source server registration and optional for source server updates.
  source_server.os_version
    string    The OS version. This parameter is mandatory for registration and optional for updates.
  source_server.oem_system
    boolean    Indicates whether the OS is an OEM OS (Windows).
  source_server.state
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
    **clearing**
    **cleared** (snapshot resources cleared)
    **clearfailed** (snapshot resource clearing failed)
    **premigready** (migration drill ready)
    **premiged** (migration drill completed)
    **premigfailed** (migration drill failed)
    **cloning**
    **cutovering** (target server being launched)
    **finished** (target server launched)
    **error**
  source_server.migration_cycle
    string    The migration stage.
    **cutovering** (target server being launched)
    **cutovered** (target server launched)
    **checking**
    **setting**
    **replicating**
    **syncing**
  target_server.id
    string    The ID of the target server in the SMS database.
  target_server.vm_id
    string    The ID of the target server. This parameter is not required for automatically created target servers.
  target_server.name
    string    The name of the target server.
  target_server.ip
    string    The IP address of the target server.
  target_server.os_type
    string    The OS type of the source server, which can be Windows or Linux. This parameter is mandatory for source server registration and optional for source server updates.
  target_server.os_version
    string    The OS version. This parameter is mandatory for registration and optional for updates.
  target_server.system_dir
    string    The system directory. This parameter is mandatory for Windows.
  target_server.disks.[N].id
    integer    The disk ID.
  target_server.disks.[N].device_use
    string    The partition function. The partition can be a general, boot, or OS partition.
    **BOOT**: boot device
    **OS**: system device
    **NORMAL**: general device
  target_server.disks.[N].disk_id
    string    The disk ID.
  target_server.disks.[N].name
    string    The disk name.
  target_server.disks.[N].physical_volumes.[N].id
    integer    The logical volume ID.
  target_server.disks.[N].physical_volumes.[N].device_use
    string    The partition function.
    **NORMAL**: general device
    **OS**: system device
    **BOOT**: boot device
  target_server.disks.[N].physical_volumes.[N].file_system
    string    The file system.
  target_server.disks.[N].physical_volumes.[N].index
    integer    No.
  target_server.disks.[N].physical_volumes.[N].mount_point
    string    The mount point.
  target_server.disks.[N].physical_volumes.[N].name
    string    Name.
  target_server.disks.[N].physical_volumes.[N].size
    integer    The size.
  target_server.disks.[N].physical_volumes.[N].used_size
    integer    The used space.
  target_server.disks.[N].physical_volumes.[N].uuid
    string    uuid
  target_server.disks.[N].physical_volumes.[N].relation_name
    string    The name of the paired disk on the Linux target ECS server.
  target_server.disks.[N].physical_volumes.[N].free_size
    integer    The idle partition space.
  target_server.disks.[N].size
    integer    The size.
  target_server.disks.[N].used_size
    integer    The used space.
  target_server.disks.[N].disk_index
    string    The disk index.
  target_server.disks.[N].os_disk
    boolean    Indicates whether the disk is the system disk.
  target_server.disks.[N].partition_style
    string    The disk partition type. This parameter is mandatory for source server registration.
    **MBR**: Master Boot Record
    **GPT**: GUID Partition Table
  target_server.disks.[N].relation_name
    string    The name of the paired disk on the Linux target ECS server.
  target_server.volume_groups.[N].components
    string    The physical volume information.
  target_server.volume_groups.[N].free_size
    integer    The available space.
  target_server.volume_groups.[N].logical_volumes.[N].block_count
    integer    The number of blocks.
  target_server.volume_groups.[N].logical_volumes.[N].block_size
    integer    Block size.
  target_server.volume_groups.[N].logical_volumes.[N].file_system
    string    The file system.
  target_server.volume_groups.[N].logical_volumes.[N].inode_size
    integer    The number of inodes.
  target_server.volume_groups.[N].logical_volumes.[N].inode_nums
    integer    The number of inodes.
  target_server.volume_groups.[N].logical_volumes.[N].device_use
    string    Partition type.
    This is not mandatory and can be left blank. The common values are as follows:
    **NORMAL**
    **OS**: system device
    **BOOT**
    **VOLUME_GROUP**
    **BTRFS**
  target_server.volume_groups.[N].logical_volumes.[N].mount_point
    string    The mount point.
  target_server.volume_groups.[N].logical_volumes.[N].name
    string    Name.
  target_server.volume_groups.[N].logical_volumes.[N].size
    integer    The size.
  target_server.volume_groups.[N].logical_volumes.[N].used_size
    integer    The used space.
  target_server.volume_groups.[N].logical_volumes.[N].free_size
    integer    The available space.
  target_server.volume_groups.[N].name
    string    Name.
  target_server.volume_groups.[N].size
    integer    Size.
  target_server.btrfs_list.[N]
    array<string>    The information about the Btrfs file systems on the source server. This parameter is mandatory for Linux. If there are no Btrfs file systems on the source server, the value is an empty array [].
  target_server.image_disk_id
    string    The ID of the disk that hosts the agent image on the target server.
  target_server.cutovered_snapshot_ids
    string    The ID of the snapshot used for rollback on the target server.
  state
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
  estimate_complete_time
    integer    The estimated completion time.
  connected
    boolean    The connection status.
  create_date
    integer    The task creation time.
  start_date
    integer    The task start time.
  finish_date
    integer    The task end time.
  migrate_speed
    number    The migration rate, in Mbit/s.
  compress_rate
    number    The compression rate.
  error_json
    string    The error message.
  total_time
    integer    The task duration.
  float_ip
    string    Retain this parameter temporarily to ensure the compatibility with the earlier versions of SMS-Agent.
  remain_seconds
    integer    The remaining migration time in seconds.
  target_snapshot_id
    string    The ID of the snapshot for the target server.
  clone_server.vm_id
    string    The ID of the cloned server.
  clone_server.name
    string    The name of the cloned server.
  clone_server.clone_error
    string    The error code returned for a clone failure.
  clone_server.clone_state
    string    The clone status.
    NOT_READY
    READY
    PREPARING
    CREATING
    ERROR
    FINISHED
  clone_server.error_msg
    string    The error message returned for a clone failure.
  sub_tasks.[N].id
    integer    The subtask ID.
  sub_tasks.[N].name
    string    The subtask name.
  sub_tasks.[N].progress
    integer    The progress of the subtask. The value is an integer ranging from 0 to 100.
  sub_tasks.[N].start_date
    integer    The start time of the subtask.
  sub_tasks.[N].end_date
    integer    The end time of the subtask. If the subtask is not complete, this parameter is left blank.
  sub_tasks.[N].migrate_speed
    number    The migration speed, in Mbit/s.
  sub_tasks.[N].user_op
    string    The user operation that triggers the subtask.
  sub_tasks.[N].process_trace
    string    The detailed progress of the migration or synchronization.
  network_check_info.domain_connectivity
    boolean    The connectivity to domain names.
  network_check_info.destination_connectivity
    boolean    The connectivity to the target server.
  network_check_info.network_delay
    number    Network latency (ms).
  network_check_info.network_jitter
    number    Network jitter (ms).
  network_check_info.migration_speed
    number    Bandwidth (Mbit/s).
  network_check_info.loss_percentage
    number    Packet loss rate (%).
  network_check_info.cpu_usage
    number    CPU usage (%).
  network_check_info.mem_usage
    number    Memory usage (%).
  network_check_info.evaluation_result
    string    The network evaluation result.
  total_cpu_usage
    number    The CPU usage of the server, in percentage.
  agent_cpu_usage
    number    The CPU usage of the Agent, in percentage.
  total_mem_usage
    number    The memory usage of the server, in MB.
  agent_mem_usage
    number    The memory usage of the Agent, in MB.
  total_disk_io
    number    The disk I/O of the server, in Mbit/s.
  agent_disk_io
    number    The disk I/O of the Agent, in Mbit/s.
  need_migration_test
    boolean    Indicates whether migration drilling is enabled.
  subtask_info
    string    The current subtask and progress.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "clone_server": null,
  "create_date": 1598435778000,
  "error_json": "",
  "estimate_complete_time": null,
  "finish_date": null,
  "float_ip": null,
  "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
  "migrate_speed": 0,
  "migration_ip": null,
  "name": "MigrationTask",
  "os_type": "WINDOWS",
  "priority": 1,
  "project_id": "xxxxxxxxxxxxxxxxxxxxxxxx00000001",
  "project_name": "project name",
  "region_id": "region id",
  "region_name": "region name",
  "source_server": {
    "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
    "ip": "192.168.0.154",
    "migration_cycle": "replicating",
    "name": "name-win16",
    "oem_system": false,
    "os_type": "WINDOWS",
    "os_version": "WINDOWS2016_64BIT",
    "state": "initialize"
  },
  "speed_limit": 0,
  "start_date": 1598435784000,
  "start_target_server": true,
  "state": "RUNNING",
  "sub_tasks": [
    {
      "end_date": null,
      "id": 7278,
      "name": "CREATE_CLOUD_SERVER",
      "process_trace": null,
      "progress": 0,
      "start_date": 1598435802000,
      "user_op": "REPLICATE"
    },
    {
      "end_date": null,
      "id": 7279,
      "name": "SSL_CONFIG",
      "process_trace": null,
      "progress": 0,
      "start_date": null,
      "user_op": "REPLICATE"
    },
    {
      "end_date": null,
      "id": 7280,
      "name": "ATTACH_AGENT_IMAGE",
      "process_trace": null,
      "progress": 0,
      "start_date": null,
      "user_op": "REPLICATE"
    },
    {
      "end_date": null,
      "id": 7281,
      "name": "FORMAT_DISK_WINDOWS",
      "process_trace": null,
      "progress": 0,
      "start_date": null,
      "user_op": "REPLICATE"
    },
    {
      "end_date": null,
      "id": 7282,
      "name": "MIGRATE_WINDOWS_BLOCK",
      "process_trace": null,
      "progress": 0,
      "start_date": null,
      "user_op": "REPLICATE"
    }
  ],
  "target_server": {
    "cutovered_snapshot_ids": null,
    "disks": [
      {
        "device_use": "OS",
        "disk_id": "0",
        "disk_index": "0",
        "id": 88008,
        "name": "Disk 1",
        "os_disk": true,
        "partition_style": "MBR",
        "physical_volumes": [
          {
            "device_use": "BOOT",
            "file_system": "NTFS",
            "free_size": 114012160,
            "id": 135055,
            "index": 1,
            "mount_point": null,
            "name": "Z:",
            "relation_name": null,
            "size": 524288000,
            "used_size": 410275840,
            "uuid": "\\\\?\\Volume{586b7157-0000-0000-0000-100000000000}\\"
          },
          {
            "device_use": "OS",
            "file_system": "NTFS",
            "free_size": 19252985856,
            "id": 135056,
            "index": 2,
            "mount_point": null,
            "name": "Y:",
            "relation_name": null,
            "size": 42423287808,
            "used_size": 23170301952,
            "uuid": "\\\\?\\Volume{586b7157-0000-0000-0000-501f00000000}\\"
          }
        ],
        "relation_name": null,
        "size": 42949672960,
        "used_size": 42947575808
      }
    ],
    "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
    "image_disk_id": null,
    "ip": null,
    "name": "",
    "os_type": "WINDOWS",
    "os_version": "WINDOWS2016_64BIT",
    "system_dir": "Y:\\Windows\\System32",
    "vm_id": "",
    "volume_groups": []
  },
  "total_time": 115,
  "type": "MIGRATE_BLOCK",
  "vm_template_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001"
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
