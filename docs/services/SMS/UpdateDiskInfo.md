# UpdateDiskInfo

更新服务器的磁盘信息，此接口会把服务器原有磁盘信息清空，然后更新成新磁盘信息。
接口仅在“待设置目的端”才能生效，开始迁移后更改磁盘信息不生效。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`PUT /v3/sources/{{source_id}}/diskinfo`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --source_id
    required    string    path    源端服务器ID
  --btrfs_list.[N].data_profile
    optional    string    body    数据配置（RAD）
  --btrfs_list.[N].default_subvol_mountpath
    optional    string    body    默认子卷挂载路径/BTRFS文件系统的挂载路径
  --btrfs_list.[N].default_subvol_name
    optional    string    body    默认子卷名称
  --btrfs_list.[N].default_subvolid
    optional    string    body    默认子卷ID
  --btrfs_list.[N].device
    optional    string    body    btrfs包含的设备名称
  --btrfs_list.[N].g_vol_used_size
    optional    integer    body    Btrfs卷已使用空间大小
  --btrfs_list.[N].global_reserve1
    optional    string    body    Btrfs文件系统信息
  --btrfs_list.[N].label
    optional    string    body    文件系统标签，若无标签为空字符串
  --btrfs_list.[N].metadata_profile
    optional    string    body    元数据配置（RAD）
  --btrfs_list.[N].name
    optional    string    body    文件系统名称
  --btrfs_list.[N].nodesize
    optional    integer    body    btrfs节点大小
  --btrfs_list.[N].sectorsize
    optional    integer    body    扇区大小
  --btrfs_list.[N].size
    optional    integer    body    文件系统数据占用大小
  --btrfs_list.[N].subvolumn.[N].is_snapshot
    optional    string    body    子卷是否为快照
  --btrfs_list.[N].subvolumn.[N].parent_id
    optional    string    body    父卷ID
  --btrfs_list.[N].subvolumn.[N].subvol_id
    optional    string    body    子卷的ID
  --btrfs_list.[N].subvolumn.[N].subvol_mount_path
    optional    string    body    子卷的挂载路径
  --btrfs_list.[N].subvolumn.[N].subvol_name
    optional    string    body    子卷的名称
  --btrfs_list.[N].subvolumn.[N].uuid
    optional    string    body    父卷的uuid
  --btrfs_list.[N].system_profile
    optional    string    body    文件系统配置（RAD）
  --btrfs_list.[N].uuid
    optional    string    body    文件系统的uuid
  --disks.[N].device_use
    optional    string    body    磁盘类型。
    无强约束，可为空值，常见取值如下
    NORMAL：平常
    OS：系统设备
    BOOT：BOOT设备
    VOLUME_GROUP：VolumeGroup组成设备
    BTRFS：BTRFS组成设备
  --disks.[N].inode_size
    optional    integer    body    inode大小
  --disks.[N].name
    optional    string    body    磁盘名称
  --disks.[N].os_disk
    optional    boolean    body    是否为系统盘
  --disks.[N].partition_style
    optional    string    body    磁盘的分区类型，添加源端时源端磁盘必选，否则无法通过后续环境检查
    （非枚举数据，来源于EVS服务）
    常见类型如：MBR：主启动记录分区，GPT：Guid Partition Table，全局分区表。
    详细类型请参考EVS服务API文档中“MBR和GPT分区形式有何区别”部分描述
  --disks.[N].physical_volumes.[N].device_use
    optional    string    body    磁盘类型。
    无强约束，可为空值，常见取值如下
    NORMAL：平常
    OS：系统设备
    BOOT：BOOT设备
    VOLUME_GROUP：VolumeGroup组成设备
    BTRFS：BTRFS组成设备
  --disks.[N].physical_volumes.[N].file_system
    optional    string    body    文件系统类型
  --disks.[N].physical_volumes.[N].index
    optional    integer    body    顺序
  --disks.[N].physical_volumes.[N].inode_nums
    optional    integer    body    inode节点数量
  --disks.[N].physical_volumes.[N].inode_size
    optional    integer    body    inode数量
  --disks.[N].physical_volumes.[N].mount_point
    optional    string    body    挂载点
  --disks.[N].physical_volumes.[N].name
    optional    string    body    名称，windows表示盘符，Linux表示设备号
  --disks.[N].physical_volumes.[N].size
    optional    integer    body    大小
  --disks.[N].physical_volumes.[N].size_per_cluster
    optional    integer    body    每个cluster大小
  --disks.[N].physical_volumes.[N].used_size
    optional    integer    body    使用大小
  --disks.[N].physical_volumes.[N].uuid
    optional    string    body    GUID，可从源端查询
  --disks.[N].relation_name
    optional    string    body    Linux系统 目的端ECS中与源端关联的磁盘名称
  --disks.[N].size
    optional    integer    body    磁盘总大小，以字节为单位
  --disks.[N].used_size
    optional    integer    body    磁盘已使用大小，以字节为单位
  --volumegroups.[N].components
    optional    string    body    Pv信息
  --volumegroups.[N].free_size
    optional    integer    body    剩余空间
  --volumegroups.[N].logical_volumes.[N].block_count
    optional    integer    body    块数量
  --volumegroups.[N].logical_volumes.[N].block_size
    optional    integer    body    块大小
  --volumegroups.[N].logical_volumes.[N].device_use
    optional    string    body    分区类型
    无强约束，可为空值，常见取值如下
    NORMAL：平常
    OS：系统设备
    BOOT：BOOT设备
    VOLUME_GROUP：VolumeGroup组成设备
    BTRFS：BTRFS组成设备
  --volumegroups.[N].logical_volumes.[N].file_system
    optional    string    body    文件系统
  --volumegroups.[N].logical_volumes.[N].free_size
    optional    integer    body    剩余空间
  --volumegroups.[N].logical_volumes.[N].inode_nums
    optional    integer    body    inode节点数量
  --volumegroups.[N].logical_volumes.[N].inode_size
    optional    integer    body    inode数量
  --volumegroups.[N].logical_volumes.[N].mount_point
    optional    string    body    挂载点
  --volumegroups.[N].logical_volumes.[N].name
    optional    string    body    名称
  --volumegroups.[N].logical_volumes.[N].size
    optional    integer    body    大小
  --volumegroups.[N].logical_volumes.[N].used_size
    optional    integer    body    使用大小
  --volumegroups.[N].name
    optional    string    body    名称
  --volumegroups.[N].size
    optional    integer    body    大小
```

## 请求示例

1. 执行 `hcloud SMS UpdateDiskInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMS UpdateDiskInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "btrfs_list": [
      {
        "data_profile": "value",
        "default_subvol_mountpath": "value",
        "default_subvol_name": "value",
        "default_subvolid": "value",
        "device": "value",
        "g_vol_used_size": 1,
        "global_reserve1": "value",
        "label": "value",
        "metadata_profile": "value",
        "name": "value",
        "nodesize": 1,
        "sectorsize": 1,
        "size": 1,
        "subvolumn": [
          {
            "is_snapshot": "value",
            "parent_id": "value",
            "subvol_id": "value",
            "subvol_mount_path": "value",
            "subvol_name": "value",
            "uuid": "value"
          }
        ],
        "system_profile": "value",
        "uuid": "value"
      }
    ],
    "disks": [
      {
        "device_use": "value",
        "inode_size": 1,
        "name": "value",
        "os_disk": true,
        "partition_style": "value",
        "physical_volumes": [
          {
            "device_use": "value",
            "file_system": "value",
            "index": 1,
            "inode_nums": 1,
            "inode_size": 1,
            "mount_point": "value",
            "name": "value",
            "size": 1,
            "size_per_cluster": 1,
            "used_size": 1,
            "uuid": "value"
          }
        ],
        "relation_name": "value",
        "size": 1,
        "used_size": 1
      }
    ],
    "volumegroups": [
      {
        "components": "value",
        "free_size": 1,
        "logical_volumes": [
          {
            "block_count": 1,
            "block_size": 1,
            "device_use": "value",
            "file_system": "value",
            "free_size": 1,
            "inode_nums": 1,
            "inode_size": 1,
            "mount_point": "value",
            "name": "value",
            "size": 1,
            "used_size": 1
          }
        ],
        "name": "value",
        "size": 1
      }
    ]
  },
  "path": {
    "source_id": "value"
  }
}
```

```bash
hcloud SMS UpdateDiskInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    更新磁盘信息成功
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```
### 错误响应示例（HTTP 403）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
