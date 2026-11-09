# UpdateDiskInfo

This API is used to overwrite the original disk information of a server with the new disk information.
This API takes effect only when the source server is in the **waiting** state. After the migration starts, the modification on the disk information does not take effect.

- Service: SMS (SMS)
- API Version: v3
- Request: `PUT /v3/sources/{{source_id}}/diskinfo`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --source_id
    required    string    path    The source server ID.
  --btrfs_list.[N].data_profile
    optional    string    body    The data profile (RAD).
  --btrfs_list.[N].default_subvol_mountpath
    optional    string    body    The mount path of the default subvolume or Btrfs file system.
  --btrfs_list.[N].default_subvol_name
    optional    string    body    The name of the default subvolume.
  --btrfs_list.[N].default_subvolid
    optional    string    body    The ID of the default subvolume.
  --btrfs_list.[N].device
    optional    string    body    The device names of the Btrfs file system.
  --btrfs_list.[N].g_vol_used_size
    optional    integer    body    The used space of the Btrfs volume.
  --btrfs_list.[N].global_reserve1
    optional    string    body    The Btrfs file system information.
  --btrfs_list.[N].label
    optional    string    body    The file system tags. If no tag exists, the value is an empty string.
  --btrfs_list.[N].metadata_profile
    optional    string    body    The metadata profile (RAD).
  --btrfs_list.[N].name
    optional    string    body    The file system name.
  --btrfs_list.[N].nodesize
    optional    integer    body    The Btrfs node size.
  --btrfs_list.[N].sectorsize
    optional    integer    body    The sector size.
  --btrfs_list.[N].size
    optional    integer    body    The space occupied by the file system data.
  --btrfs_list.[N].subvolumn.[N].is_snapshot
    optional    string    body    Indicates whether the subvolume is a snapshot.
  --btrfs_list.[N].subvolumn.[N].parent_id
    optional    string    body    The parent volume ID.
  --btrfs_list.[N].subvolumn.[N].subvol_id
    optional    string    body    The subvolume ID.
  --btrfs_list.[N].subvolumn.[N].subvol_mount_path
    optional    string    body    The mount path of the subvolume.
  --btrfs_list.[N].subvolumn.[N].subvol_name
    optional    string    body    The subvolume name.
  --btrfs_list.[N].subvolumn.[N].uuid
    optional    string    body    The UUID of the parent volume.
  --btrfs_list.[N].system_profile
    optional    string    body    The file system profile (RAD).
  --btrfs_list.[N].uuid
    optional    string    body    The file system UUID.
  --disks.[N].device_use
    optional    string    body    Disk type.
    This is not mandatory and can be left blank. The common values are as follows:
    **NORMAL**
    **OS**: system device
    **BOOT**
    **VOLUME_GROUP**
    **BTRFS**
  --disks.[N].inode_size
    optional    integer    body    The inode size.
  --disks.[N].name
    optional    string    body    The disk name.
  --disks.[N].os_disk
    optional    boolean    body    Indicates whether the disk is the system disk.
  --disks.[N].partition_style
    optional    string    body    Disk partition type. This parameter is mandatory when the source server is added. Otherwise, the subsequent environment check will fail.
    Options (required by EVS):
    **MBR**: Master Boot Record
    **GPT**: GUID Partition Table**
    **Partition Table**
    For details, see the description of differences between MBR and GPT in the EVS API document.
  --disks.[N].physical_volumes.[N].device_use
    optional    string    body    Disk type.
    This is not mandatory and can be left blank. The common values are as follows:
    **NORMAL**
    **OS**: system device
    **BOOT**
    **VOLUME_GROUP**
    **BTRFS**
  --disks.[N].physical_volumes.[N].file_system
    optional    string    body    The file system type.
  --disks.[N].physical_volumes.[N].index
    optional    integer    body    The serial number.
  --disks.[N].physical_volumes.[N].inode_nums
    optional    integer    body    The number of inodes.
  --disks.[N].physical_volumes.[N].inode_size
    optional    integer    body    The number of inodes.
  --disks.[N].physical_volumes.[N].mount_point
    optional    string    body    The mount point.
  --disks.[N].physical_volumes.[N].name
    optional    string    body    The volume name. In Windows, it indicates the drive letter, and in Linux, it indicates the device ID.
  --disks.[N].physical_volumes.[N].size
    optional    integer    body    The size.
  --disks.[N].physical_volumes.[N].size_per_cluster
    optional    integer    body    The size of each cluster.
  --disks.[N].physical_volumes.[N].used_size
    optional    integer    body    The used space.
  --disks.[N].physical_volumes.[N].uuid
    optional    string    body    The GUID, which can be obtained from the source server.
  --disks.[N].relation_name
    optional    string    body    The name of the paired disk on the Linux target ECS server.
  --disks.[N].size
    optional    integer    body    The disk size, in bytes.
  --disks.[N].used_size
    optional    integer    body    The used disk space, in bytes.
  --volumegroups.[N].components
    optional    string    body    The physical volume information.
  --volumegroups.[N].free_size
    optional    integer    body    The available space.
  --volumegroups.[N].logical_volumes.[N].block_count
    optional    integer    body    The number of blocks.
  --volumegroups.[N].logical_volumes.[N].block_size
    optional    integer    body    Block size.
  --volumegroups.[N].logical_volumes.[N].device_use
    optional    string    body    Partition type.
    This is not mandatory and can be left blank. The common values are as follows:
    **NORMAL**
    **OS**: system device
    **BOOT**
    **VOLUME_GROUP**
    **BTRFS**
  --volumegroups.[N].logical_volumes.[N].file_system
    optional    string    body    The file system.
  --volumegroups.[N].logical_volumes.[N].free_size
    optional    integer    body    The available space.
  --volumegroups.[N].logical_volumes.[N].inode_nums
    optional    integer    body    The number of inodes.
  --volumegroups.[N].logical_volumes.[N].inode_size
    optional    integer    body    The number of inodes.
  --volumegroups.[N].logical_volumes.[N].mount_point
    optional    string    body    The mount point.
  --volumegroups.[N].logical_volumes.[N].name
    optional    string    body    Name.
  --volumegroups.[N].logical_volumes.[N].size
    optional    integer    body    The size.
  --volumegroups.[N].logical_volumes.[N].used_size
    optional    integer    body    The used space.
  --volumegroups.[N].name
    optional    string    body    Name.
  --volumegroups.[N].size
    optional    integer    body    Size.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMS UpdateDiskInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMS UpdateDiskInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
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
        "device_use": "string",
        "inode_size": 0,
        "name": "string",
        "os_disk": true,
        "partition_style": "string",
        "physical_volumes": [
          {
            "device_use": "string",
            "file_system": "NTFS",
            "index": 1,
            "inode_nums": 0,
            "inode_size": 0,
            "mount_point": "null",
            "name": "(Reserved)",
            "size": 0,
            "size_per_cluster": 0,
            "used_size": 0,
            "uuid": "\\\\?\\Volume{f03444e4-7874-11e5-80b3-806e6f6e6963}\\"
          }
        ],
        "relation_name": "string",
        "size": 0,
        "used_size": 0
      }
    ],
    "volumegroups": [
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
  "path": {
    "source_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMS UpdateDiskInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    The disk information was updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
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
