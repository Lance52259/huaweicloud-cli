# ShowServer

After the migration Agent reports the source server information to SMS, SMS checks the migration feasibility. This API returns the basic information and check results of the source server.

- Service: SMS (SMS)
- API Version: v3
- Request: `GET /v3/sources/{{source_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --source_id
    required    string    path    The ID of the source server in SMS.
```

## Examples

```bash
hcloud SMS ShowServer --cli-profile=profileName --source_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    The source server ID.
  ip
    string    The IP address of the source server.
  name
    string    The source server name in SMS.
  hostname
    string    The hostname of the source server. This parameter is mandatory for source server registration and optional for source server updates.
  enterprise_project_id
    string    Enterprise project ID.
  add_date
    integer    The time when the source server was registered.
  os_type
    string    The OS type of the source server, which can be Windows or Linux. This parameter is mandatory for source server registration and optional for source server updates.
  os_version
    string    The OS version. This parameter is mandatory for registration and optional for updates.
  oem_system
    boolean    Indicates whether the OS is an OEM OS (Windows).
  state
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
  connected
    boolean    Indicate whether the Agent installed on the source server is connected to SMS.
  firmware
    string    The boot mode of the source server, which can be BIOS or UEFI.
  init_target_server.disks.[N].name
    string    The disk name.
  init_target_server.disks.[N].size
    integer    The disk size, in bytes.
  init_target_server.disks.[N].device_use
    string    The disk function.
    **BOOT**: boot device
    **OS**: system device
    **NORMAL**: general device
  init_target_server.disks.[N].used_size
    integer    The used disk space, in bytes.
  init_target_server.disks.[N].physical_volumes.[N].device_use
    string    The partition function. The partition can be a general, boot, or OS partition.
  init_target_server.disks.[N].physical_volumes.[N].file_system
    string    The file system type.
  init_target_server.disks.[N].physical_volumes.[N].index
    integer    The serial number.
  init_target_server.disks.[N].physical_volumes.[N].mount_point
    string    The mount point.
  init_target_server.disks.[N].physical_volumes.[N].name
    string    The volume name. In Windows, it indicates the drive letter, and in Linux, it indicates the device ID.
  init_target_server.disks.[N].physical_volumes.[N].size
    integer    The size.
  init_target_server.disks.[N].physical_volumes.[N].inode_size
    integer    The number of inodes.
  init_target_server.disks.[N].physical_volumes.[N].used_size
    integer    The used space.
  init_target_server.disks.[N].physical_volumes.[N].uuid
    string    The GUID, which can be obtained from the source server.
  init_target_server.volume_groups.[N].components
    string    The physical volume information.
  init_target_server.volume_groups.[N].free_size
    integer    The available space.
  init_target_server.volume_groups.[N].logical_volumes.[N].block_count
    integer    The number of blocks.
  init_target_server.volume_groups.[N].logical_volumes.[N].block_size
    integer    Block size.
  init_target_server.volume_groups.[N].logical_volumes.[N].file_system
    string    The file system.
  init_target_server.volume_groups.[N].logical_volumes.[N].inode_size
    integer    The number of inodes.
  init_target_server.volume_groups.[N].logical_volumes.[N].inode_nums
    integer    The number of inodes.
  init_target_server.volume_groups.[N].logical_volumes.[N].device_use
    string    Partition type.
    This is not mandatory and can be left blank. The common values are as follows:
    **NORMAL**
    **OS**: system device
    **BOOT**
    **VOLUME_GROUP**
    **BTRFS**
  init_target_server.volume_groups.[N].logical_volumes.[N].mount_point
    string    The mount point.
  init_target_server.volume_groups.[N].logical_volumes.[N].name
    string    Name.
  init_target_server.volume_groups.[N].logical_volumes.[N].size
    integer    The size.
  init_target_server.volume_groups.[N].logical_volumes.[N].used_size
    integer    The used space.
  init_target_server.volume_groups.[N].logical_volumes.[N].free_size
    integer    The available space.
  init_target_server.volume_groups.[N].name
    string    Name.
  init_target_server.volume_groups.[N].size
    integer    Size.
  cpu_quantity
    integer    The number of CPUs on the source server.
  memory
    integer    The physical memory size (MB) of the source server.
  current_task.id
    string    The task ID.
  current_task.name
    string    The task name.
  current_task.type
    string    The migration project type.
    **MIGRATE_BLOCK**
    **MIGRATE_FILE**
  current_task.state
    string    The task status.
  current_task.start_date
    integer    The start time.
  current_task.speed_limit
    integer    The migration rate limit.
  current_task.migrate_speed
    number    The migration speed.
  current_task.start_target_server
    boolean    Indicates whether the target server is started.
  current_task.vm_template_id
    string    The server template ID.
  current_task.region_id
    string    region_id
  current_task.project_name
    string    The project name.
  current_task.project_id
    string    The project ID.
  current_task.target_server.vm_id
    string    The target server ID.
  current_task.target_server.name
    string    The name of the target server.
  current_task.log_collect_status
    string    The log collection status.
    **INIT** (ready)
    **UPLOADING**
    **UPLOAD_FAIL**
    **UPLOADED**
  current_task.exist_server
    boolean    Indicates whether an existing server is used as the target server.
  current_task.use_public_ip
    boolean    Indicates whether a public IP address is used for migration.
  current_task.clone_server.vm_id
    string    The ID of the cloned server.
  current_task.clone_server.name
    string    The name of the cloned server.
  current_task.clone_server.clone_error
    string    The error code returned for a clone failure.
  current_task.clone_server.clone_state
    string    The clone status.
    NOT_READY
    READY
    PREPARING
    CREATING
    ERROR
    FINISHED
  current_task.clone_server.error_msg
    string    The error message returned for a clone failure.
  current_task.subtask_info
    string    The current subtask and progress.
  disks.[N].name
    string    The disk name.
  disks.[N].partition_style
    string    Disk partition type. This parameter is mandatory when the source server is added. Otherwise, the subsequent environment check will fail.
    Options (required by EVS):
    **MBR**: Master Boot Record
    **GPT**: GUID Partition Table**
    **Partition Table**
    For details, see the description of differences between MBR and GPT in the EVS API document.
  disks.[N].device_use
    string    Disk type.
    This is not mandatory and can be left blank. The common values are as follows:
    **NORMAL**
    **OS**: system device
    **BOOT**
    **VOLUME_GROUP**
    **BTRFS**
  disks.[N].size
    integer    The disk size, in bytes.
  disks.[N].used_size
    integer    The used disk space, in bytes.
  disks.[N].physical_volumes.[N].device_use
    string    Disk type.
    This is not mandatory and can be left blank. The common values are as follows:
    **NORMAL**
    **OS**: system device
    **BOOT**
    **VOLUME_GROUP**
    **BTRFS**
  disks.[N].physical_volumes.[N].file_system
    string    The file system type.
  disks.[N].physical_volumes.[N].index
    integer    The serial number.
  disks.[N].physical_volumes.[N].mount_point
    string    The mount point.
  disks.[N].physical_volumes.[N].name
    string    The volume name. In Windows, it indicates the drive letter, and in Linux, it indicates the device ID.
  disks.[N].physical_volumes.[N].size
    integer    The size.
  disks.[N].physical_volumes.[N].used_size
    integer    The used space.
  disks.[N].physical_volumes.[N].inode_size
    integer    The number of inodes.
  disks.[N].physical_volumes.[N].inode_nums
    integer    The number of inodes.
  disks.[N].physical_volumes.[N].uuid
    string    The GUID, which can be obtained from the source server.
  disks.[N].physical_volumes.[N].size_per_cluster
    integer    The size of each cluster.
  disks.[N].os_disk
    boolean    Indicates whether the disk is the system disk.
  disks.[N].relation_name
    string    The name of the paired disk on the Linux target ECS server.
  disks.[N].inode_size
    integer    The inode size.
  volume_groups.[N].components
    string    The physical volume information.
  volume_groups.[N].free_size
    integer    The available space.
  volume_groups.[N].logical_volumes.[N].block_count
    integer    The number of blocks.
  volume_groups.[N].logical_volumes.[N].block_size
    integer    Block size.
  volume_groups.[N].logical_volumes.[N].file_system
    string    The file system.
  volume_groups.[N].logical_volumes.[N].inode_size
    integer    The number of inodes.
  volume_groups.[N].logical_volumes.[N].inode_nums
    integer    The number of inodes.
  volume_groups.[N].logical_volumes.[N].device_use
    string    Partition type.
    This is not mandatory and can be left blank. The common values are as follows:
    **NORMAL**
    **OS**: system device
    **BOOT**
    **VOLUME_GROUP**
    **BTRFS**
  volume_groups.[N].logical_volumes.[N].mount_point
    string    The mount point.
  volume_groups.[N].logical_volumes.[N].name
    string    Name.
  volume_groups.[N].logical_volumes.[N].size
    integer    The size.
  volume_groups.[N].logical_volumes.[N].used_size
    integer    The used space.
  volume_groups.[N].logical_volumes.[N].free_size
    integer    The available space.
  volume_groups.[N].name
    string    Name.
  volume_groups.[N].size
    integer    Size.
  btrfs_list.[N].name
    string    The file system name.
  btrfs_list.[N].label
    string    The file system tags. If no tag exists, the value is an empty string.
  btrfs_list.[N].uuid
    string    The file system UUID.
  btrfs_list.[N].device
    string    The device names of the Btrfs file system.
  btrfs_list.[N].size
    integer    The space occupied by the file system data.
  btrfs_list.[N].nodesize
    integer    The Btrfs node size.
  btrfs_list.[N].sectorsize
    integer    The sector size.
  btrfs_list.[N].data_profile
    string    The data profile (RAD).
  btrfs_list.[N].system_profile
    string    The file system profile (RAD).
  btrfs_list.[N].metadata_profile
    string    The metadata profile (RAD).
  btrfs_list.[N].global_reserve1
    string    The Btrfs file system information.
  btrfs_list.[N].g_vol_used_size
    integer    The used space of the Btrfs volume.
  btrfs_list.[N].default_subvolid
    string    The ID of the default subvolume.
  btrfs_list.[N].default_subvol_name
    string    The name of the default subvolume.
  btrfs_list.[N].default_subvol_mountpath
    string    The mount path of the default subvolume or Btrfs file system.
  btrfs_list.[N].subvolumn.[N].uuid
    string    The UUID of the parent volume.
  btrfs_list.[N].subvolumn.[N].is_snapshot
    string    Indicates whether the subvolume is a snapshot.
  btrfs_list.[N].subvolumn.[N].subvol_id
    string    The subvolume ID.
  btrfs_list.[N].subvolumn.[N].parent_id
    string    The parent volume ID.
  btrfs_list.[N].subvolumn.[N].subvol_name
    string    The subvolume name.
  btrfs_list.[N].subvolumn.[N].subvol_mount_path
    string    The mount path of the subvolume.
  networks.[N].name
    string    The NIC name.
  networks.[N].ip
    string    The IP address bound to the NIC.
  networks.[N].ipv6
    string    The IPv6 address.
  networks.[N].netmask
    string    The subnet mask.
  networks.[N].gateway
    string    Gateway.
  networks.[N].mtu
    integer    The NIC MTU. This parameter is mandatory for Linux.
  networks.[N].mac
    string    The first MAC address in the list must not be empty.
  networks.[N].id
    string    The database record ID.
  checks.[N].id
    integer    The check item ID.
  checks.[N].params.[N]
    array<string>    Parameters.
  checks.[N].name
    string    The check item name.
  checks.[N].result
    string    The check result.
    **OK**: The check is passed.
    **WARN**: A warning is generated.
    **ERROR**: The check fails.
  checks.[N].error_code
    string    The returned error code.
  checks.[N].error_or_warn
    string    The error or warning.
  checks.[N].error_params
    string    The parameters that failed the check.
  migration_cycle
    string    The migration stage.
    **cutovering** (target server being launched)
    **cutovered** (target server launched)
    **checking**
    **setting**
    **replicating**
    **syncing**
  state_action_time
    integer    The timestamp when the status of the source server last changed. The source server status is defined by **state**.
  replicatesize
    integer    The amount of data that has been migrated, in bytes.
  totalsize
    integer    The total amount of data to be migrated, in bytes.
  last_visit_time
    integer    The timestamp when the Agent connection status last changed.
  stage_action_time
    integer    The timestamp when the migration stage of the source server last changed. The migration stage is defined by **migration_cycle**.
  agent_version
    string    The Agent version.
  has_tc
    boolean    Indicates whether TC is installed. This parameter is mandatory for Linux.
  start_type
    string    Start mode.
    The value can be **MANUAL**, **AUTO**, or empty. No verification is performed.
    The default value is **MANUAL**. Other values indicate that the server is started registered with the MgC platform.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "add_date": 1598435769000,
  "agent_version": "6.1.8",
  "checks": [
    {
      "error_code": null,
      "error_or_warn": null,
      "error_params": "",
      "id": 524146,
      "name": "OS_VERSION",
      "params": [
        ""
      ],
      "result": "OK"
    },
    {
      "error_code": null,
      "error_or_warn": null,
      "error_params": "",
      "id": 524147,
      "name": "FIRMWARE",
      "params": [
        ""
      ],
      "result": "OK"
    },
    {
      "error_code": null,
      "error_or_warn": null,
      "error_params": "",
      "id": 524148,
      "name": "CPU",
      "params": [
        ""
      ],
      "result": "OK"
    },
    {
      "error_code": null,
      "error_or_warn": null,
      "error_params": "",
      "id": 524149,
      "name": "MEMORY",
      "params": [
        ""
      ],
      "result": "OK"
    },
    {
      "error_code": null,
      "error_or_warn": null,
      "error_params": "",
      "id": 524150,
      "name": "SYSTEM_ROOT",
      "params": [
        ""
      ],
      "result": "OK"
    },
    {
      "error_code": null,
      "error_or_warn": null,
      "error_params": "",
      "id": 524151,
      "name": "PARTITION_STYLE",
      "params": [
        ""
      ],
      "result": "OK"
    },
    {
      "error_code": null,
      "error_or_warn": null,
      "error_params": "",
      "id": 524152,
      "name": "FILE_SYSTEM",
      "params": [
        ""
      ],
      "result": "OK"
    },
    {
      "error_code": null,
      "error_or_warn": null,
      "error_params": "",
      "id": 524153,
      "name": "FREE_SPACE",
      "params": [
        ""
      ],
      "result": "OK"
    },
    {
      "error_code": null,
      "error_or_warn": null,
      "error_params": "",
      "id": 524154,
      "name": "OEM_SYSTEM",
      "params": [
        ""
      ],
      "result": "OK"
    },
    {
      "error_code": null,
      "error_or_warn": null,
      "error_params": "",
      "id": 524155,
      "name": "DRIVER_FILE",
      "params": [
        ""
      ],
      "result": "OK"
    },
    {
      "error_code": null,
      "error_or_warn": null,
      "error_params": "",
      "id": 524156,
      "name": "SERVICE",
      "params": [
        ""
      ],
      "result": "OK"
    },
    {
      "error_code": null,
      "error_or_warn": null,
      "error_params": "",
      "id": 524157,
      "name": "ACCOUNT_RIGHTS",
      "params": [
        ""
      ],
      "result": "OK"
    }
  ],
  "connected": true,
  "cpu_quantity": 1,
  "current_task": {
    "clone_server": null,
    "exist_server": false,
    "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
    "log_collect_status": "INIT",
    "name": "MigrationTask",
    "project_id": "xxxxxxxxxxxxxxxxxxxxxxxx00000001",
    "project_name": "project_name",
    "region_id": "region_id",
    "speed_limit": 0,
    "start_target_server": true,
    "state": "RUNNING",
    "target_server": {
      "name": "",
      "vm_id": ""
    },
    "type": "MIGRATE_BLOCK",
    "use_public_ip": true,
    "vm_template_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001"
  },
  "disks": [
    {
      "device_use": "BOOT",
      "name": "Disk 0",
      "os_disk": false,
      "partition_style": "MBR",
      "physical_volumes": [
        {
          "device_use": "BOOT",
          "file_system": "NTFS",
          "index": 1,
          "mount_point": null,
          "name": "(Reserved)",
          "size": 524288000,
          "used_size": 410275840,
          "uuid": "\\\\?\\Volume{586b7157-0000-0000-0000-100000000000}\\"
        },
        {
          "device_use": "OS",
          "file_system": "NTFS",
          "index": 2,
          "mount_point": null,
          "name": "C:\\",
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
  "firmware": "BIOS",
  "hostname": "sms-win16",
  "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
  "init_target_server": {
    "disks": [
      {
        "device_use": "OS",
        "name": "Disk 0",
        "physical_volumes": [
          {
            "device_use": "BOOT",
            "file_system": "NTFS",
            "index": 1,
            "mount_point": null,
            "name": "(Reserved)",
            "size": 524288000,
            "used_size": 410275840,
            "uuid": "\\\\?\\Volume{586b7157-0000-0000-0000-100000000000}\\"
          },
          {
            "device_use": "OS",
            "file_system": "NTFS",
            "index": 2,
            "mount_point": null,
            "name": "C:\\",
            "size": 42423287808,
            "used_size": 23170301952,
            "uuid": "\\\\?\\Volume{586b7157-0000-0000-0000-501f00000000}\\"
          }
        ],
        "size": 42949672960,
        "used_size": 42947575808
      }
    ],
    "volume_groups": []
  },
  "ip": "192.168.0.154",
  "last_visit_time": 1598435801422,
  "memory": 2146553856,
  "migration_cycle": "replicating",
  "name": "sms-win16",
  "networks": [
    {
      "gateway": null,
      "ip": null,
      "mac": "dac20cd4f6318ca6458673b0046ddcc89e936df292d0806cb868ba63a817853c",
      "mtu": 0,
      "name": null,
      "netmask": null
    }
  ],
  "oem_system": false,
  "os_type": "WINDOWS",
  "os_version": "WINDOWS2016_64BIT",
  "replicatesize": 0,
  "stage_action_time": 1598435768945,
  "state": "initialize",
  "state_action_time": 1598435783569,
  "totalsize": 0,
  "volume_groups": []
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
