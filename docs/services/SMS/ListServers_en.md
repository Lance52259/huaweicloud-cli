# ListServers

After the Agent installed on a source server is started, the Agent registers the source server information with SMS. This API is used to list registered source servers.

- Service: SMS (SMS)
- API Version: v3
- Request: `GET /v3/sources`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --connected
    optional    boolean    query    Indicates whether to query source servers that are disconnected from SMS.
  --enterprise_project_id
    optional    string    query    The ID of the enterprise project to be queried.
  --id
    optional    string    query    The source server ID.
  --ip
    optional    string    query    The IP address of the source server.
  --ipv6
    optional    string    query    IPv6 address of the source server. The IP address is preferentially used for query.
  --is_consistency_result_exist
    optional    boolean    query    Indicates whether there are consistency verification results.
  --limit
    optional    integer    query    The number of source servers recorded on each page. **0** indicates that the default value **200** is used.
  --migproject
    optional    string    query    The migration project ID. If this parameter is specified, only the source servers in the project are queried.
  --migration_cycle
    optional    string    query    **checking**: indicates that the check is in progress.
    **setting**: indicates that the configuration is in progress.
    **replicating**: indicates that the data is being replicated.
    **syncing**: indicates that the data is being synchronized.
    **cutovering**: indicates that the target server for the source server is being launched.
    **cutovered**: indicates that the target server for the source server is launched.
  --name
    optional    string    query    The source server name.
  --offset
    optional    integer    query    The offset. The default value is **0**.
  --state
    optional    string    query    The source server status.
    **unavailable**: The source server fails the environment check.
    **waiting**: indicates that the source server is waiting for migration.
    **initialize**: indicates that the migration of the source server is being initialized.
    **replicate**: indicates that the source server is being replicated.
    **syncing**: indicates that the source server is being synchronized.
    **stopping**: indicates that the migration of source server is being stopped.
    **stopped** indicates that the migration of source server is stopped.
    **skipping**: indicates that the migration of source server is being skipped.
    **deleting**: indicates that the migration task of source server is being deleted.
    **clearing**: The snapshot resources are being cleared.
    **cleared**: The snapshot resources have been cleared.
    **clearfailed**: The snapshot resources fail to be cleared.
    **premigready**: The migration drill is ready.
    **premiged**: The migration drill has been completed.
    **premigfailed**: The migration drill fails.
    **cloning**: indicates that the target server for the source server is being cloned.
    **cutovering**: indicates that the target server for the source server is being launched.
    **finished**: indicates that the target server for the source server is launched.
    **error**: indicated that an error occurs.
  --vm_id
    optional    string    query    ID of the clone server on the platform.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMS ListServers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMS ListServers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "connected": true,
    "enterprise_project_id": "value",
    "id": "value",
    "ip": "value",
    "ipv6": "value",
    "is_consistency_result_exist": true,
    "limit": 1,
    "migproject": "value",
    "migration_cycle": "value",
    "name": "value",
    "offset": 1,
    "state": "value",
    "vm_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMS ListServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    The total number of source servers that meet the query criteria, which is not affected by **limit** and **offset**.
  source_servers.[N].id
    string    The source server ID.
  source_servers.[N].ip
    string    The IP address of the source server.
  source_servers.[N].name
    string    The source server name.
  source_servers.[N].enterprise_project_id
    string    Enterprise project ID.
  source_servers.[N].add_date
    integer    The time when the source server was registered.
  source_servers.[N].os_type
    string    The OS type of the source server, which can be Windows or Linux.
  source_servers.[N].os_version
    string    The OS version, for example, **CENTOS7.6**.
  source_servers.[N].oem_system
    boolean    Indicates whether the OS is an OEM OS (Windows).
  source_servers.[N].state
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
  source_servers.[N].connected
    boolean    Indicates whether the source server is properly connected to SMS.
  source_servers.[N].cpu_quantity
    integer    The number of CPUs on the source server.
  source_servers.[N].memory
    integer    The physical memory size of the source server, in bytes.
  source_servers.[N].current_task.id
    string    The task ID.
  source_servers.[N].current_task.name
    string    The task name.
  source_servers.[N].current_task.type
    string    The migration project type.
    **MIGRATE_BLOCK**
    **MIGRATE_FILE**
  source_servers.[N].current_task.state
    string    The task status.
  source_servers.[N].current_task.estimate_complete_time
    integer    The estimated end time.
  source_servers.[N].current_task.start_date
    integer    The start time.
  source_servers.[N].current_task.speed_limit
    integer    The migration rate limit.
  source_servers.[N].current_task.migrate_speed
    number    The migration speed.
  source_servers.[N].current_task.compress_rate
    number    The compression rate.
  source_servers.[N].current_task.start_target_server
    boolean    Indicates whether the target server is started.
  source_servers.[N].current_task.vm_template_id
    string    The server template ID.
  source_servers.[N].current_task.region_id
    string    region_id
  source_servers.[N].current_task.project_name
    string    The project name.
  source_servers.[N].current_task.project_id
    string    The project ID.
  source_servers.[N].current_task.target_server.vm_id
    string    The target server ID.
  source_servers.[N].current_task.target_server.name
    string    The name of the target server.
  source_servers.[N].current_task.log_collect_status
    string    The log collection status.
    **INIT** (ready)
    **UPLOADING**
    **UPLOAD_FAIL**
    **UPLOADED**
  source_servers.[N].current_task.exist_server
    boolean    Indicates whether an existing server is used as the target server.
  source_servers.[N].current_task.use_public_ip
    boolean    Indicates whether a public IP address is used for migration.
  source_servers.[N].current_task.clone_server.vm_id
    string    The ID of the cloned server.
  source_servers.[N].current_task.clone_server.name
    string    The name of the cloned server.
  source_servers.[N].current_task.clone_server.clone_error
    string    The error code returned for a clone failure.
  source_servers.[N].current_task.clone_server.clone_state
    string    The clone status.
    NOT_READY
    READY
    PREPARING
    CREATING
    ERROR
    FINISHED
  source_servers.[N].current_task.clone_server.error_msg
    string    The error message returned for a clone failure.
  source_servers.[N].current_task.remain_seconds
    integer    The remaining migration time in seconds.
  source_servers.[N].current_task.log_bucket
    string    The name of the bucket to which logs are uploaded.
  source_servers.[N].current_task.log_expire
    integer    The validity period of the share link.
  source_servers.[N].current_task.log_upload_time
    integer    The log upload time.
  source_servers.[N].current_task.log_share_url
    string    The share URL.
  source_servers.[N].current_task.subtask_info
    string    The current subtask and progress.
  source_servers.[N].checks.[N].id
    integer    The check item ID.
  source_servers.[N].checks.[N].params.[N]
    array<string>    Parameters.
  source_servers.[N].checks.[N].name
    string    The check item name.
  source_servers.[N].checks.[N].result
    string    The check result.
    **OK**: The check is passed.
    **WARN**: A warning is generated.
    **ERROR**: The check fails.
  source_servers.[N].checks.[N].error_code
    string    The returned error code.
  source_servers.[N].checks.[N].error_or_warn
    string    The error or warning.
  source_servers.[N].checks.[N].error_params
    string    The parameters that failed the check.
  source_servers.[N].init_target_server.disks.[N].name
    string    The disk name.
  source_servers.[N].init_target_server.disks.[N].size
    integer    The disk size, in bytes.
  source_servers.[N].init_target_server.disks.[N].device_use
    string    The disk function.
    **BOOT**: boot device
    **OS**: system device
    **NORMAL**: general device
  source_servers.[N].init_target_server.disks.[N].used_size
    integer    The used disk space, in bytes.
  source_servers.[N].init_target_server.disks.[N].physical_volumes.[N].device_use
    string    The partition function. The partition can be a general, boot, or OS partition.
  source_servers.[N].init_target_server.disks.[N].physical_volumes.[N].file_system
    string    The file system type.
  source_servers.[N].init_target_server.disks.[N].physical_volumes.[N].index
    integer    The serial number.
  source_servers.[N].init_target_server.disks.[N].physical_volumes.[N].mount_point
    string    The mount point.
  source_servers.[N].init_target_server.disks.[N].physical_volumes.[N].name
    string    The volume name. In Windows, it indicates the drive letter, and in Linux, it indicates the device ID.
  source_servers.[N].init_target_server.disks.[N].physical_volumes.[N].size
    integer    The size.
  source_servers.[N].init_target_server.disks.[N].physical_volumes.[N].inode_size
    integer    The number of inodes.
  source_servers.[N].init_target_server.disks.[N].physical_volumes.[N].used_size
    integer    The used space.
  source_servers.[N].init_target_server.disks.[N].physical_volumes.[N].uuid
    string    The GUID, which can be obtained from the source server.
  source_servers.[N].init_target_server.volume_groups.[N].components
    string    The physical volume information.
  source_servers.[N].init_target_server.volume_groups.[N].free_size
    integer    The available space.
  source_servers.[N].init_target_server.volume_groups.[N].logical_volumes.[N].block_count
    integer    The number of blocks.
  source_servers.[N].init_target_server.volume_groups.[N].logical_volumes.[N].block_size
    integer    Block size.
  source_servers.[N].init_target_server.volume_groups.[N].logical_volumes.[N].file_system
    string    The file system.
  source_servers.[N].init_target_server.volume_groups.[N].logical_volumes.[N].inode_size
    integer    The number of inodes.
  source_servers.[N].init_target_server.volume_groups.[N].logical_volumes.[N].inode_nums
    integer    The number of inodes.
  source_servers.[N].init_target_server.volume_groups.[N].logical_volumes.[N].device_use
    string    Partition type.
    This is not mandatory and can be left blank. The common values are as follows:
    **NORMAL**
    **OS**: system device
    **BOOT**
    **VOLUME_GROUP**
    **BTRFS**
  source_servers.[N].init_target_server.volume_groups.[N].logical_volumes.[N].mount_point
    string    The mount point.
  source_servers.[N].init_target_server.volume_groups.[N].logical_volumes.[N].name
    string    Name.
  source_servers.[N].init_target_server.volume_groups.[N].logical_volumes.[N].size
    integer    The size.
  source_servers.[N].init_target_server.volume_groups.[N].logical_volumes.[N].used_size
    integer    The used space.
  source_servers.[N].init_target_server.volume_groups.[N].logical_volumes.[N].free_size
    integer    The available space.
  source_servers.[N].init_target_server.volume_groups.[N].name
    string    Name.
  source_servers.[N].init_target_server.volume_groups.[N].size
    integer    Size.
  source_servers.[N].replicatesize
    integer    The volume of migrated data, in bytes.
  source_servers.[N].stage_action_time
    integer    The time when the migration stage of the source server last changed. The migration stage is defined by **migration_cycle**.
  source_servers.[N].totalsize
    integer    The volume of data to be migrated, in bytes.
  source_servers.[N].last_visit_time
    integer    The time when the Agent connection status last changed.
  source_servers.[N].migration_cycle
    string    The migration stage.
    **cutovering** (target server being launched)
    **cutovered** (target server launched)
    **checking**
    **setting**
    **replicating**
    **syncing**
  source_servers.[N].state_action_time
    integer    The time when the status of the source server last changed. The source server status is defined by **state**.
  source_servers.[N].is_consistency_result_exist
    boolean    Indicates whether there are consistency verification results.
  source_servers.[N].has_tc
    boolean    Indicates whether TC is installed. This parameter is mandatory for Linux.
  source_servers.[N].start_type
    string    Start mode.
    The value can be **MANUAL**, **AUTO**, or empty. No verification is performed.
    The default value is **MANUAL**. Other values indicate that the server is started registered with the MgC platform.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 10,
  "source_servers": [
    {
      "add_date": 1598417717000,
      "checks": [
        {
          "error_code": null,
          "error_params": "",
          "id": 524062,
          "name": "OS_VERSION",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524063,
          "name": "FIRMWARE",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524064,
          "name": "CPU",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524065,
          "name": "MEMORY",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524066,
          "name": "SYSTEM_ROOT",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524067,
          "name": "PARTITION_STYLE",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524068,
          "name": "FILE_SYSTEM",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524069,
          "name": "FREE_SPACE",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524070,
          "name": "OEM_SYSTEM",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524071,
          "name": "DRIVER_FILE",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524072,
          "name": "SERVICE",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524073,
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
        "estimate_complete_time": null,
        "exist_server": false,
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "log_collect_status": "INIT",
        "migrate_speed": 0,
        "name": "MigrationTask",
        "project_id": "xxxxxxxxxxxxxxxxxxxxxxxx00000001",
        "project_name": "project_name",
        "region_id": "region_id",
        "remain_seconds": null,
        "speed_limit": 0,
        "start_date": 1598417771000,
        "start_target_server": true,
        "state": "MIGRATE_SUCCESS",
        "target_server": {
          "name": "sms-test",
          "vm_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001"
        },
        "type": "MIGRATE_BLOCK",
        "use_public_ip": true,
        "vm_template_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001"
      },
      "enterprise_project_id": 0,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "init_target_server": {
        "disks": [
          {
            "device_use": "OS",
            "name": "Disk 0",
            "size": 42949672960
          }
        ]
      },
      "ip": "192.168.0.1",
      "last_visit_time": 1598434312002,
      "memory": 2146557952,
      "migration_cycle": "cutovered",
      "name": "sms-test",
      "oem_system": false,
      "os_type": "WINDOWS",
      "os_version": "WINDOWS2008_R2_64BIT",
      "replicatesize": 0,
      "stage_action_time": 1598419352959,
      "start_type": "MANUAL",
      "state": "finished",
      "state_action_time": 1598419352959,
      "totalsize": 0
    },
    {
      "add_date": 1598417612000,
      "checks": [
        {
          "error_code": null,
          "error_params": "",
          "id": 524050,
          "name": "OS_VERSION",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524051,
          "name": "FIRMWARE",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524052,
          "name": "CPU",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524053,
          "name": "MEMORY",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524054,
          "name": "SYSTEM_ROOT",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524055,
          "name": "PARTITION_STYLE",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524056,
          "name": "FILE_SYSTEM",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524057,
          "name": "FREE_SPACE",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524058,
          "name": "OEM_SYSTEM",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524059,
          "name": "DRIVER_FILE",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524060,
          "name": "SERVICE",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524061,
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
        "estimate_complete_time": null,
        "exist_server": false,
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "log_collect_status": "INIT",
        "migrate_speed": 0,
        "name": "MigrationTask",
        "project_id": "xxxxxxxxxxxxxxxxxxxxxxxx00000001",
        "project_name": "project_name",
        "region_id": "region_id",
        "remain_seconds": null,
        "speed_limit": 0,
        "start_date": 1598417627000,
        "start_target_server": true,
        "state": "MIGRATE_SUCCESS",
        "target_server": {
          "name": "e2e-sms-win16",
          "vm_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001"
        },
        "type": "MIGRATE_BLOCK",
        "use_public_ip": true,
        "vm_template_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001"
      },
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "init_target_server": {
        "disks": [
          {
            "device_use": "OS",
            "name": "Disk 0",
            "size": 42949672960
          }
        ]
      },
      "ip": "192.168.0.154",
      "last_visit_time": 1598434316810,
      "memory": 2146553856,
      "migration_cycle": "cutovered",
      "name": "sms-win16",
      "oem_system": false,
      "os_type": "WINDOWS",
      "os_version": "WINDOWS2016_64BIT",
      "replicatesize": 0,
      "stage_action_time": 1598419339661,
      "start_type": "AUTO",
      "state": "finished",
      "state_action_time": 1598419339661,
      "totalsize": 0
    },
    {
      "add_date": 1598417551000,
      "checks": [
        {
          "error_code": null,
          "error_params": "",
          "id": 524038,
          "name": "OS_VERSION",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524039,
          "name": "CPU",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524040,
          "name": "MEMORY",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524041,
          "name": "PARAVIRTUALIZATION",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524042,
          "name": "FIRMWARE",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524043,
          "name": "BOOT_LOADER",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524044,
          "name": "RSYNC",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524045,
          "name": "RAW_DEVICES",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524046,
          "name": "DISK_INFO",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524047,
          "name": "PARTITION_STYLE",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524048,
          "name": "FILE_SYSTEM",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 524049,
          "name": "LINUX_BLOCK_SUPPORT",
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
        "estimate_complete_time": null,
        "exist_server": false,
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "log_collect_status": "INIT",
        "migrate_speed": 0,
        "name": "MigrationTask",
        "project_id": "xxxxxxxxxxxxxxxxxxxxxxxx00000001",
        "project_name": "project_name",
        "region_id": "region_id",
        "remain_seconds": null,
        "speed_limit": 0,
        "start_date": 1598417588000,
        "start_target_server": true,
        "state": "MIGRATE_FAIL",
        "target_server": {
          "name": "e2e-sms-centos",
          "vm_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001"
        },
        "type": "MIGRATE_BLOCK",
        "use_public_ip": true,
        "vm_template_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001"
      },
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "init_target_server": {
        "disks": [
          {
            "device_use": "BOOT",
            "name": "/dev/vda",
            "size": 42949672960
          }
        ]
      },
      "ip": "192.168.77.77",
      "last_visit_time": 1598434308889,
      "memory": 1038716928,
      "migration_cycle": "syncing",
      "name": "sms-centos",
      "oem_system": false,
      "os_type": "LINUX",
      "os_version": "CENTOS_7_4_64BIT",
      "replicatesize": 42949672960,
      "stage_action_time": 1598428182454,
      "start_type": "",
      "state": "error",
      "state_action_time": 1598428182454,
      "totalsize": 42949672960
    },
    {
      "add_date": 1598417522000,
      "checks": [],
      "connected": false,
      "cpu_quantity": 1,
      "current_task": null,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "init_target_server": {
        "disks": [
          {
            "device_use": "BOOT",
            "name": "/dev/vda",
            "size": 42949672960
          },
          {
            "device_use": "NORMAL",
            "name": "/dev/vdb",
            "size": 21474836480
          }
        ]
      },
      "ip": "192.168.0.235",
      "last_visit_time": 1598417521795,
      "memory": 1032556544,
      "migration_cycle": "checking",
      "name": "sms-ubuntu",
      "oem_system": false,
      "os_type": "LINUX",
      "os_version": "UBUNTU_18_4_64BIT",
      "replicatesize": 0,
      "stage_action_time": 1598417521797,
      "start_type": "MANUAL",
      "state": "unavailable",
      "state_action_time": null,
      "totalsize": 0
    },
    {
      "add_date": 1598403465000,
      "checks": [
        {
          "error_code": null,
          "error_params": "",
          "id": 523970,
          "name": "OS_VERSION",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523971,
          "name": "FIRMWARE",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523972,
          "name": "CPU",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523973,
          "name": "MEMORY",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523974,
          "name": "SYSTEM_ROOT",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523975,
          "name": "PARTITION_STYLE",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523976,
          "name": "FILE_SYSTEM",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523977,
          "name": "FREE_SPACE",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523978,
          "name": "OEM_SYSTEM",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523979,
          "name": "DRIVER_FILE",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523980,
          "name": "SERVICE",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523981,
          "name": "ACCOUNT_RIGHTS",
          "params": [
            ""
          ],
          "result": "OK"
        }
      ],
      "connected": false,
      "cpu_quantity": 1,
      "current_task": null,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "init_target_server": {
        "disks": [
          {
            "device_use": "OS",
            "name": "Disk 0",
            "size": 42949672960
          }
        ]
      },
      "ip": "192.168.178.214",
      "last_visit_time": 1598403588140,
      "memory": 2146553856,
      "migration_cycle": "checking",
      "name": "sms-sms2",
      "oem_system": false,
      "os_type": "WINDOWS",
      "os_version": "WINDOWS2012_R2_64BIT",
      "replicatesize": 0,
      "stage_action_time": 1598403465315,
      "start_type": "MANUAL",
      "state": "waiting",
      "state_action_time": 1598403465414,
      "totalsize": 0
    },
    {
      "add_date": 1598369476000,
      "checks": [],
      "connected": false,
      "cpu_quantity": 4,
      "current_task": null,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "init_target_server": {
        "disks": [
          {
            "device_use": "BOOT|OS",
            "name": "sda",
            "size": 85899345920
          },
          {
            "device_use": "NORMAL",
            "name": "sdb",
            "size": 214748364800
          }
        ]
      },
      "ip": "192.168.0.1",
      "last_visit_time": 1598369475725,
      "memory": 8581140480,
      "migration_cycle": "checking",
      "name": "linux sources",
      "oem_system": false,
      "os_type": "LINUX",
      "os_version": "REDHAT_7_3_64BIT",
      "replicatesize": 0,
      "stage_action_time": 1598369475726,
      "start_type": "MANUAL",
      "state": "unavailable",
      "state_action_time": null,
      "totalsize": 0
    },
    {
      "add_date": 1598351694000,
      "checks": [],
      "connected": false,
      "cpu_quantity": 4,
      "current_task": null,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "init_target_server": {
        "disks": [
          {
            "device_use": "BOOT|OS",
            "name": "sda",
            "size": 85899345920
          },
          {
            "device_use": "NORMAL",
            "name": "sdb",
            "size": 214748364800
          }
        ]
      },
      "ip": "192.168.0.1",
      "last_visit_time": 1598351693857,
      "memory": 8581140480,
      "migration_cycle": "checking",
      "name": "linux sources",
      "oem_system": false,
      "os_type": "LINUX",
      "os_version": "REDHAT_7_3_64BIT",
      "replicatesize": 0,
      "stage_action_time": 1598351693858,
      "start_type": "MANUAL",
      "state": "unavailable",
      "state_action_time": null,
      "totalsize": 0
    },
    {
      "add_date": 1598348080000,
      "checks": [],
      "connected": false,
      "cpu_quantity": 4,
      "current_task": null,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "init_target_server": {
        "disks": [
          {
            "device_use": "BOOT|OS",
            "name": "sda",
            "size": 85899345920
          },
          {
            "device_use": "NORMAL",
            "name": "sdb",
            "size": 214748364800
          }
        ]
      },
      "ip": "192.168.0.1",
      "last_visit_time": 1598348079781,
      "memory": 8581140480,
      "migration_cycle": "checking",
      "name": "linux sources",
      "oem_system": false,
      "os_type": "LINUX",
      "os_version": "REDHAT_7_3_64BIT",
      "replicatesize": 0,
      "stage_action_time": 1598348079782,
      "start_type": "MANUAL",
      "state": "unavailable",
      "state_action_time": null,
      "totalsize": 0
    },
    {
      "add_date": 1598326505000,
      "checks": [
        {
          "error_code": "SMS.6504",
          "error_params": "",
          "id": 523794,
          "name": "OS_VERSION",
          "params": [
            ""
          ],
          "result": "ERROR"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523795,
          "name": "CPU",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523796,
          "name": "MEMORY",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523797,
          "name": "PARAVIRTUALIZATION",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523798,
          "name": "FIRMWARE",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523799,
          "name": "BOOT_LOADER",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523800,
          "name": "RSYNC",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523801,
          "name": "RAW_DEVICES",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523802,
          "name": "DISK_INFO",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523803,
          "name": "PARTITION_STYLE",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523804,
          "name": "FILE_SYSTEM",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523805,
          "name": "LINUX_BLOCK_SUPPORT",
          "params": [
            ""
          ],
          "result": "OK"
        }
      ],
      "connected": false,
      "cpu_quantity": 1,
      "current_task": null,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "init_target_server": {
        "disks": [
          {
            "device_use": "BOOT",
            "name": "/dev/vda",
            "size": 42949672960
          },
          {
            "device_use": "NORMAL",
            "name": "/dev/vdb",
            "size": 42949672960
          }
        ]
      },
      "ip": "192.168.0.239",
      "last_visit_time": 1598423828868,
      "memory": 1926860800,
      "migration_cycle": "checking",
      "name": "sms-centos7",
      "oem_system": false,
      "os_type": "LINUX",
      "os_version": "CENTOS_8_5_64BIT",
      "replicatesize": 0,
      "stage_action_time": 1598326505378,
      "start_type": "MANUAL",
      "state": "unavailable",
      "state_action_time": 1598326505459,
      "totalsize": 0
    },
    {
      "add_date": 1598238727000,
      "checks": [
        {
          "error_code": null,
          "error_params": "",
          "id": 523686,
          "name": "OS_VERSION",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523687,
          "name": "CPU",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523688,
          "name": "MEMORY",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523689,
          "name": "PARAVIRTUALIZATION",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523690,
          "name": "FIRMWARE",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523691,
          "name": "BOOT_LOADER",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523692,
          "name": "RSYNC",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523693,
          "name": "RAW_DEVICES",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523694,
          "name": "DISK_INFO",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523695,
          "name": "PARTITION_STYLE",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": null,
          "error_params": "",
          "id": 523696,
          "name": "FILE_SYSTEM",
          "params": [
            ""
          ],
          "result": "OK"
        },
        {
          "error_code": "SMS.6617",
          "error_params": "",
          "id": 523697,
          "name": "LINUX_BLOCK_SUPPORT",
          "params": [
            ""
          ],
          "result": "WARN"
        }
      ],
      "connected": true,
      "cpu_quantity": 1,
      "current_task": {
        "clone_server": null,
        "estimate_complete_time": null,
        "exist_server": false,
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "log_collect_status": "INIT",
        "migrate_speed": 0,
        "name": "MigrationTask",
        "project_id": "xxxxxxxxxxxxxxxxxxxxxxxx00000001",
        "project_name": "project_name",
        "region_id": "region_id",
        "remain_seconds": null,
        "speed_limit": 0,
        "start_date": 1598239243000,
        "start_target_server": true,
        "state": "MIGRATE_SUCCESS",
        "target_server": {
          "name": "smsc-test",
          "vm_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001"
        },
        "type": "MIGRATE_FILE",
        "use_public_ip": true,
        "vm_template_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001"
      },
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "init_target_server": {
        "disks": [
          {
            "device_use": "BOOT",
            "name": "/dev/vda",
            "size": 42949672960
          },
          {
            "device_use": "NORMAL",
            "name": "/dev/vdb",
            "size": 10737418240
          }
        ]
      },
      "ip": "192.168.0.65",
      "last_visit_time": 1598434314748,
      "memory": 1043931136,
      "migration_cycle": "cutovered",
      "name": "smsc-test",
      "oem_system": false,
      "os_type": "LINUX",
      "os_version": "CENTOS_6_5_64BIT",
      "replicatesize": 0,
      "stage_action_time": 1598240178677,
      "start_type": "MANUAL",
      "state": "finished",
      "state_action_time": 1598240178677,
      "totalsize": 0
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
