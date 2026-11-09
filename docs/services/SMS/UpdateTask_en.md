# UpdateTask

This API is used to update a migration task with a specified ID.

- Service: SMS (SMS)
- API Version: v3
- Request: `PUT /v3/tasks/{{task_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --task_id
    required    string    path    The migration task ID.
  --clone_server.clone_error
    optional    string    body    The error code returned for a clone failure.
  --clone_server.clone_state
    optional    string    body    The clone status.
    NOT_READY
    READY
    PREPARING
    CREATING
    ERROR
    FINISHED
  --clone_server.error_msg
    optional    string    body    The error message returned for a clone failure.
  --clone_server.name
    optional    string    body    The name of the cloned server.
  --clone_server.vm_id
    optional    string    body    The ID of the cloned server.
  --cutovered_snapshot_ids
    optional    string    body    ID of the snapshot for cutover.
  --enterprise_project
    optional    string    body    Enterprise project ID.
  --exist_server
    optional    boolean    body    Indicates whether an existing server is used as the target server. **true** indicates that an existing server is used as the target server. **false** indicates that the target server is newly created.
  --image_disk_id
    optional    string    body    Disk ID of the image agent on the target server.
  --migration_ip
    optional    string    body    The IP address of the target server.
    For public network migration, enter the EIP.
    For Direct Connect migration, enter the private IP address.
    If **use_ipv6** is set to **true**, the value must be in the IPv6 format. If **use_ipv6** is set to **false**, the value must be in the IPv4 format.
  --name
    optional    string    body    Task name (customizable).
    The value can contain only letters, digits, underscores (_), and hyphens (-).
  --project_id
    optional    string    body    The ID of the project to which the target server belongs.
  --project_name
    optional    string    body    The name of the project to which the target server belongs.
  --region_id
    optional    string    body    The ID of the region where the target server is located.
  --region_name
    optional    string    body    The name of the region where the target server is located.
  --snapshot_ids
    optional    string    body    Snapshot ID of the target server. Separate IDs with semicolons (;).
  --speed_limit
    optional    integer    body    The migration rate limit, in Mbit/s.
  --target_disk_ids
    optional    string    body    Disk ID array of the target server. Separate IDs with spaces. The length of a single ID cannot exceed 255 characters.
  --target_server.account_rights
    optional    boolean    body    Indicates whether the account has the required permissions. This parameter is mandatory for Windows.
  --target_server.boot_loader
    optional    string    body    The system boot loader, which can be GRUB or LILO. This parameter is mandatory for Linux.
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
  --target_server.cpu_quantity
    optional    integer    body    The number of vCPUs.
  --target_server.cutovered_snapshot_ids
    optional    string    body    The ID of the snapshot used for rollback on the target server.
  --target_server.disks.[N].device_use
    optional    string    body    The partition function. The partition can be a general, boot, or OS partition.
    **BOOT**: boot device
    **OS**: system device
    **NORMAL**: general device
  --target_server.disks.[N].disk_id
    optional    string    body    The disk ID.
  --target_server.disks.[N].disk_index
    optional    string    body    The disk index.
  --target_server.disks.[N].id
    optional    integer    body    The disk ID.
  --target_server.disks.[N].name
    optional    string    body    The disk name.
  --target_server.disks.[N].os_disk
    optional    boolean    body    Indicates whether the disk is the system disk.
  --target_server.disks.[N].partition_style
    optional    string    body    The disk partition type. This parameter is mandatory for source server registration.
    **MBR**: Master Boot Record
    **GPT**: GUID Partition Table
  --target_server.disks.[N].physical_volumes.[N].device_use
    optional    string    body    The partition function.
    **NORMAL**: general device
    **OS**: system device
    **BOOT**: boot device
  --target_server.disks.[N].physical_volumes.[N].file_system
    optional    string    body    The file system.
  --target_server.disks.[N].physical_volumes.[N].free_size
    optional    integer    body    The idle partition space.
  --target_server.disks.[N].physical_volumes.[N].id
    optional    integer    body    The logical volume ID.
  --target_server.disks.[N].physical_volumes.[N].index
    optional    integer    body    No.
  --target_server.disks.[N].physical_volumes.[N].mount_point
    optional    string    body    The mount point.
  --target_server.disks.[N].physical_volumes.[N].name
    optional    string    body    Name.
  --target_server.disks.[N].physical_volumes.[N].relation_name
    optional    string    body    The name of the paired disk on the Linux target ECS server.
  --target_server.disks.[N].physical_volumes.[N].size
    optional    integer    body    The size.
  --target_server.disks.[N].physical_volumes.[N].used_size
    optional    integer    body    The used space.
  --target_server.disks.[N].physical_volumes.[N].uuid
    optional    string    body    uuid
  --target_server.disks.[N].relation_name
    optional    string    body    The name of the paired disk on the Linux target ECS server.
  --target_server.disks.[N].size
    optional    integer    body    The size.
  --target_server.disks.[N].used_size
    optional    integer    body    The used space.
  --target_server.domain_id
    optional    string    body    The tenant domain ID.
  --target_server.driver_files
    optional    boolean    body    Indicates whether any driver files are missing. This parameter is mandatory for Windows.
  --target_server.firmware
    optional    string    body    The boot mode of the server, which can be BIOS or UEFI.
  --target_server.flavor
    optional    string    body    The flavor of the target server.
  --target_server.has_rsync
    optional    boolean    body    Indicates whether rsync is installed. This parameter is mandatory for Linux.
  --target_server.hostname
    optional    string    body    The hostname of the server. This parameter is mandatory for registration and optional for updates.
  --target_server.id
    optional    string    body    The ID of the server in the SMS database.
  --target_server.image_disk_id
    optional    string    body    The ID of the disk that hosts the agent image on the target server.
  --target_server.ip
    optional    string    body    The IP address of the server. This parameter is mandatory for registration and optional for updates.
  --target_server.memory
    optional    integer    body    The memory size, in MB.
  --target_server.name
    optional    string    body    The server name.
  --target_server.networks.[N].gateway
    optional    string    body    Gateway.
  --target_server.networks.[N].id
    optional    string    body    The database record ID.
  --target_server.networks.[N].ip
    optional    string    body    The IP address bound to the NIC.
  --target_server.networks.[N].ipv6
    optional    string    body    The IPv6 address.
  --target_server.networks.[N].mac
    optional    string    body    The first MAC address in the list must not be empty.
  --target_server.networks.[N].mtu
    optional    integer    body    The NIC MTU. This parameter is mandatory for Linux.
  --target_server.networks.[N].name
    optional    string    body    The NIC name.
  --target_server.networks.[N].netmask
    optional    string    body    The subnet mask.
  --target_server.os_type
    optional    string    body    The OS type of the server, which can be Windows or Linux. This parameter is mandatory for source server registration and optional for source server updates.
  --target_server.os_version
    optional    string    body    The OS version. This parameter is mandatory for registration and optional for updates.
  --target_server.paravirtualization
    optional    boolean    body    Indicates whether the source server is paravirtualized. This parameter is mandatory for Linux.
  --target_server.raw_devices
    optional    string    body    The list of raw devices. This parameter is mandatory for Linux.
  --target_server.snapshot_ids
    optional    string    body    The ID of the snapshot for the target server.
  --target_server.system_dir
    optional    string    body    The system directory. This parameter is mandatory for Windows.
  --target_server.system_services
    optional    boolean    body    Indicates whether there are abnormal services. This parameter is mandatory for Windows.
  --target_server.vm_id
    optional    string    body    The ID of the target server. This parameter is not required for automatically created target servers.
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
  --type
    optional    string    body    The task type. This parameter is mandatory for creating a task and optional for updating a task.
    **MIGRATE_FILE**
    **MIGRATE_BLOCK**
  --use_ipv6
    optional    boolean    body    Whether the IP address of the destination server uses IPv6.
  --use_public_ip
    optional    boolean    body    Public network or not.
  --vm_template_id
    optional    string    body    The template ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMS UpdateTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMS UpdateTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "clone_server": {
      "clone_error": "string",
      "clone_state": "NOT_READY",
      "error_msg": "string",
      "name": "string",
      "vm_id": "string"
    },
    "cutovered_snapshot_ids": "string",
    "enterprise_project": "string",
    "exist_server": true,
    "image_disk_id": "string",
    "migration_ip": "string",
    "name": "string",
    "project_id": "string",
    "project_name": "string",
    "region_id": "string",
    "region_name": "string",
    "snapshot_ids": "string",
    "speed_limit": 0,
    "target_disk_ids": "string",
    "target_server": {
      "account_rights": true,
      "boot_loader": "GRUB",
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
      "cpu_quantity": 0,
      "cutovered_snapshot_ids": "string",
      "disks": [
        {
          "device_use": "OS",
          "disk_id": "string",
          "disk_index": "string",
          "id": 0,
          "name": "Disk 0",
          "os_disk": true,
          "partition_style": "MBR",
          "physical_volumes": [
            {
              "device_use": "BOOT",
              "file_system": "NTFS",
              "free_size": 0,
              "id": 0,
              "index": 1,
              "mount_point": "null",
              "name": "(Reserved)",
              "relation_name": "string",
              "size": 0,
              "used_size": 0,
              "uuid": "\\\\?\\Volume{f03444e4-7874-11e5-80b3-806e6f6e6963}\\"
            }
          ],
          "relation_name": "string",
          "size": 0,
          "used_size": 0
        }
      ],
      "domain_id": "string",
      "driver_files": true,
      "firmware": "BIOS",
      "flavor": "string",
      "has_rsync": true,
      "hostname": "string",
      "id": "string",
      "image_disk_id": "string",
      "ip": "string",
      "memory": 0,
      "name": "string",
      "networks": [
        {
          "gateway": "string",
          "id": "string",
          "ip": "string",
          "ipv6": "string",
          "mac": "string",
          "mtu": 0,
          "name": "string",
          "netmask": "string"
        }
      ],
      "os_type": "WINDOWS",
      "os_version": "string",
      "paravirtualization": true,
      "raw_devices": "string",
      "snapshot_ids": "string",
      "system_dir": "string",
      "system_services": true,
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
  },
  "path": {
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMS UpdateTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    The task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001"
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
