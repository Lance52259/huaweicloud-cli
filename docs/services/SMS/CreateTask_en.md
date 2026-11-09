# CreateTask

This API is used to create a migration task for a source server.

- Service: SMS (SMS)
- API Version: v3
- Request: `POST /v3/tasks`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --name
    required    string    body    Task name. The value can contain only letters, digits, underscores (_), and hyphens (-).
  --project_id
    required    string    body    The project ID.
  --project_name
    required    string    body    The project name.
  --region_id
    required    string    body    region ID
  --region_name
    required    string    body    The region name.
  --source_server.id
    required    string    body    The source server ID.
  --target_server.name
    required    string    body    Name.
  --target_server.vm_id
    required    string    body    VM ID
  --type
    required    string    body    The task type.
    **MIGRATE_FILE**
    **MIGRATE_BLOCK**
  --auto_start
    optional    boolean    body    Indicates whether to automatically start the migration.
  --clonevm_template_id
    optional    string    body    The ID of the template for cloning the target server.
  --exist_server
    optional    boolean    body    Checks whether the service exists. If yes, create the task.
  --is_need_consistency_check
    optional    boolean    body    Indicates whether consistency verification is enabled.
  --migration_ip
    optional    string    body    The IP address used for migration. This parameter is not required if the target server is automatically created.
    If **use_ipv6** is set to **false**, **migration_ip** must be in the IPv4 format. If **use_ipv6** is set to **true**, **migration_ip** must be in the IPv6 format.
  --need_migration_test
    optional    boolean    body    Indicates whether migration drilling is enabled.
  --os_type
    optional    string    body    The OS type.
    **WINDOWS**
    **LINUX**
  --over_speed_threshold
    optional    number    body    The overspeed threshold for stopping migration. This is a protection measure. If the migration speed exceeds the threshold, the task is stopped. It is used to control the consumption of resources (especially network bandwidth) during the migration to ensure that the overall system performance is not affected by a single migration task. The unit is percentage.
  --priority
    optional    integer    body    Priority. The default value is **1**.
  --speed_limit
    optional    integer    body    The migration speed limit.
  --start_network_check
    optional    boolean    body    Indicates whether network performance measurement is enabled.
  --start_target_server
    optional    boolean    body    Indicates whether the target server is started after the migration is complete.
  --syncing
    optional    boolean    body    Indicates whether to perform a continuous synchronization after the first replication. If this parameter is not specified, the default value **false** is used.
  --target_server.btrfs_list.[N].data_profile
    optional    string    body    The data profile (RAD).
  --target_server.btrfs_list.[N].default_subvol_mountpath
    optional    string    body    The mount path of the default subvolume or Btrfs file system.
  --target_server.btrfs_list.[N].default_subvol_name
    optional    string    body    The name of the default subvolume.
  --target_server.btrfs_list.[N].default_subvolid
    optional    string    body    The ID of the default subvolume.
  --target_server.btrfs_list.[N].device
    optional    string    body    The device names of the Btrfs file system.
  --target_server.btrfs_list.[N].g_vol_used_size
    optional    integer    body    The used space of the Btrfs volume.
  --target_server.btrfs_list.[N].global_reserve1
    optional    string    body    The Btrfs file system information.
  --target_server.btrfs_list.[N].label
    optional    string    body    The file system tags. If no tag exists, the value is an empty string.
  --target_server.btrfs_list.[N].metadata_profile
    optional    string    body    The metadata profile (RAD).
  --target_server.btrfs_list.[N].name
    optional    string    body    The file system name.
  --target_server.btrfs_list.[N].nodesize
    optional    integer    body    The Btrfs node size.
  --target_server.btrfs_list.[N].sectorsize
    optional    integer    body    The sector size.
  --target_server.btrfs_list.[N].size
    optional    integer    body    The space occupied by the file system data.
  --target_server.btrfs_list.[N].subvolumn.[N].is_snapshot
    optional    string    body    Indicates whether the subvolume is a snapshot.
  --target_server.btrfs_list.[N].subvolumn.[N].parent_id
    optional    string    body    The parent volume ID.
  --target_server.btrfs_list.[N].subvolumn.[N].subvol_id
    optional    string    body    The subvolume ID.
  --target_server.btrfs_list.[N].subvolumn.[N].subvol_mount_path
    optional    string    body    The mount path of the subvolume.
  --target_server.btrfs_list.[N].subvolumn.[N].subvol_name
    optional    string    body    The subvolume name.
  --target_server.btrfs_list.[N].subvolumn.[N].uuid
    optional    string    body    The UUID of the parent volume.
  --target_server.btrfs_list.[N].system_profile
    optional    string    body    The file system profile (RAD).
  --target_server.btrfs_list.[N].uuid
    optional    string    body    The file system UUID.
  --target_server.disks.[N].device_use
    optional    string    body    Disk type, which is only used for information display and is not verified.
    **BOOT**: disk where the boot partition is located.
    **OS**: disk where the OS is located.
    **NORMAL**: common disk.
  --target_server.disks.[N].disk_id
    optional    string    body    The disk ID. This parameter is not required if the target server is automatically created.
  --target_server.disks.[N].name
    optional    string    body    The disk name. Set this parameter to **Disk X** based on the disk sequence.
  --target_server.disks.[N].physical_volumes.[N].device_use
    optional    string    body    The partition function. The partition can be a general, boot, or OS partition.
  --target_server.disks.[N].physical_volumes.[N].file_system
    optional    string    body    The file system type.
  --target_server.disks.[N].physical_volumes.[N].index
    optional    integer    body    The serial number.
  --target_server.disks.[N].physical_volumes.[N].inode_size
    optional    integer    body    The number of inodes.
  --target_server.disks.[N].physical_volumes.[N].mount_point
    optional    string    body    The mount point.
  --target_server.disks.[N].physical_volumes.[N].name
    optional    string    body    The volume name. In Windows, it indicates the drive letter, and in Linux, it indicates the device ID.
  --target_server.disks.[N].physical_volumes.[N].size
    optional    integer    body    The size.
  --target_server.disks.[N].physical_volumes.[N].used_size
    optional    integer    body    The used space.
  --target_server.disks.[N].physical_volumes.[N].uuid
    optional    string    body    The GUID, which can be obtained from the source server.
  --target_server.disks.[N].size
    optional    integer    body    The size.
  --target_server.disks.[N].used_size
    optional    integer    body    The used space.
  --target_server.volume_groups.[N].components
    optional    string    body    The physical volume information.
  --target_server.volume_groups.[N].free_size
    optional    integer    body    The available space.
  --target_server.volume_groups.[N].logical_volumes.[N].block_count
    optional    integer    body    The number of blocks.
  --target_server.volume_groups.[N].logical_volumes.[N].block_size
    optional    integer    body    Block size.
  --target_server.volume_groups.[N].logical_volumes.[N].device_use
    optional    string    body    Partition type.
    This is not mandatory and can be left blank. The common values are as follows:
    **NORMAL**
    **OS**: system device
    **BOOT**
    **VOLUME_GROUP**
    **BTRFS**
  --target_server.volume_groups.[N].logical_volumes.[N].file_system
    optional    string    body    The file system.
  --target_server.volume_groups.[N].logical_volumes.[N].free_size
    optional    integer    body    The available space.
  --target_server.volume_groups.[N].logical_volumes.[N].inode_nums
    optional    integer    body    The number of inodes.
  --target_server.volume_groups.[N].logical_volumes.[N].inode_size
    optional    integer    body    The number of inodes.
  --target_server.volume_groups.[N].logical_volumes.[N].mount_point
    optional    string    body    The mount point.
  --target_server.volume_groups.[N].logical_volumes.[N].name
    optional    string    body    Name.
  --target_server.volume_groups.[N].logical_volumes.[N].size
    optional    integer    body    The size.
  --target_server.volume_groups.[N].logical_volumes.[N].used_size
    optional    integer    body    The used space.
  --target_server.volume_groups.[N].name
    optional    string    body    Name.
  --target_server.volume_groups.[N].size
    optional    integer    body    Size.
  --use_ipv6
    optional    boolean    body    Indicates whether IPv6 is used.
  --use_public_ip
    optional    boolean    body    Indicates whether a public IP address is used for migration.
  --vm_template_id
    optional    string    body    The template used to create target servers automatically.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMS CreateTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMS CreateTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auto_start": true,
    "clonevm_template_id": "string",
    "exist_server": true,
    "is_need_consistency_check": true,
    "migration_ip": "string",
    "name": "string",
    "need_migration_test": true,
    "os_type": "WINDOWS",
    "over_speed_threshold": 50,
    "priority": 0,
    "project_id": "string",
    "project_name": "string",
    "region_id": "string",
    "region_name": "string",
    "source_server": {
      "id": "dcdbe339-b02d-4578-95a1-9c9c547dxxxx"
    },
    "speed_limit": 100,
    "start_network_check": true,
    "start_target_server": true,
    "syncing": true,
    "target_server": {
      "btrfs_list": [
        {
          "data_profile": "string",
          "default_subvol_mountpath": "string",
          "default_subvol_name": "string",
          "default_subvolid": "string",
          "device": "string",
          "g_vol_used_size": 0,
          "global_reserve1": "string",
          "label": "string",
          "metadata_profile": "string",
          "name": "/dev/vdb1",
          "nodesize": 0,
          "sectorsize": 0,
          "size": 0,
          "subvolumn": [
            {
              "is_snapshot": "string",
              "parent_id": "string",
              "subvol_id": "string",
              "subvol_mount_path": "string",
              "subvol_name": "string",
              "uuid": "string"
            }
          ],
          "system_profile": "string",
          "uuid": "string"
        }
      ],
      "disks": [
        {
          "device_use": "OS",
          "disk_id": "string",
          "name": "Disk 0",
          "physical_volumes": [
            {
              "device_use": "BOOT",
              "file_system": "NTFS",
              "index": 1,
              "inode_size": 0,
              "mount_point": "null",
              "name": "(Reserved)",
              "size": 0,
              "used_size": 0,
              "uuid": "\\\\?\\Volume{f03444e4-7874-11e5-80b3-806e6f6e6963}\\"
            }
          ],
          "size": 0,
          "used_size": 0
        }
      ],
      "name": "string",
      "vm_id": "string",
      "volume_groups": [
        {
          "components": "/dev/vdd",
          "free_size": 0,
          "logical_volumes": [
            {
              "block_count": 0,
              "block_size": 0,
              "device_use": "string",
              "file_system": "ext4",
              "free_size": 0,
              "inode_nums": 0,
              "inode_size": 128,
              "mount_point": "/mnt/data1",
              "name": "/dev/mapper/l1170-lvg",
              "size": 0,
              "used_size": 0
            }
          ],
          "name": "l1170",
          "size": 0
        }
      ]
    },
    "type": "MIGRATE_FILE",
    "use_ipv6": true,
    "use_public_ip": true,
    "vm_template_id": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMS CreateTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    The task ID returned when the task is created successfully.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "xxxxxxxxxxxxxxxxxxxxxxxx00000001"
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
