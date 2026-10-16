# RegisterServer

上报源端服务器信息，上报成功后会在sms服务器列表中看到对应的源端服务器信息。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`POST /v3/sources`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --agent_version
    required    string    body    Agent版本
  --name
    required    string    body    用来区分不同源端服务器的名称
  --networks.[N].mac
    required    string    body    列表中第一个Mac地址必须非空
  --os_type
    required    string    body    源端服务器的OS类型，分为Windows和Linux，注册必选，更新非必选
  --os_version
    required    string    body    操作系统版本，注册必选，更新非必选
  --account_rights
    optional    boolean    body    权限是否满足要求
    Windows场景必选，否则无法通过后续环境检查
  --boot_loader
    optional    string    body    系统引导类型
    仅允许“GRUB”取值，Linux场景必选，否则无法通过后续环境检查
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
  --cpu_quantity
    optional    integer    body    CPU个数，单位vCPU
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
  --domain_id
    optional    string    body    租户的domainId
  --driver_files
    optional    boolean    body    是否缺少驱动文件
    Windows场景必选，否则无法通过后续环境检查
  --firmware
    optional    string    body    源端服务器启动类型，如BIOS或者UEFI
  --has_rsync
    optional    boolean    body    是否安装rsync组件，Linux系统此参数为必选，否则无法通过后续环境检查
  --has_tc
    optional    boolean    body    是否安装tc组件，Linux系统此参数为必选，否则无法通过后续环境检查
  --hostname
    optional    string    body    源端主机名
  --id
    optional    string    body    源端在SMS数据库中的ID
  --io_read_wait
    optional    number    body    磁盘IO读时延，单位为ms
  --ip
    optional    string    body    源端服务器ip，格式需满足ip标准格式。ip与ipv6必填一个。
  --ipv6
    optional    string    body    源端服务器ip，格式需满足ipv6标准格式。ip与ipv6必填一个。
  --kernel_version
    optional    string    body    内核版本信息
  --linux_block_check
    optional    string    body    Linux操作系统块检查
  --memory
    optional    integer    body    内存大小，单位MB
  --migration_cycle
    optional    string    body    迁移周期
    cutovering:启动目的端中
    cutovered:启动目的端完成
    checking:检查中
    setting:设置中
    replicating:复制中
    syncing:同步中
  --networks.[N].gateway
    optional    string    body    网关
  --networks.[N].id
    optional    string    body    数据库ID
  --networks.[N].ip
    optional    string    body    该网卡绑定的IP
  --networks.[N].ipv6
    optional    string    body    IPv6地址
  --networks.[N].mtu
    optional    integer    body    Linux必选，网卡的MTU
  --networks.[N].name
    optional    string    body    网卡的名称
  --networks.[N].netmask
    optional    string    body    掩码
  --oem_system
    optional    boolean    body    是否是OEM操作系统(Windows)
  --paravirtualization
    optional    boolean    body    源端是否是半虚拟化
    Linux场景必选，否则无法通过后续环境检查
  --platform
    optional    string    body    平台信息:
    hw：华为 
    ali：阿里
    aws：亚马逊
    azure：微软云
    gcp：谷歌云
    tencent：腾讯云
    vmware：VMware
    hyperv：HyperV
    other：其他
    default：默认
  --raw_devices
    optional    string    body    裸设备列表
    Linux场景必选，否则无法通过后续环境检查
  --start_type
    optional    string    body    启动方式
    可以取值MANUAL、AUTO或者空，不进行校验。
    默认值取值MANUAL，其余则表示从MGC平台启动
  --state
    optional    string    body    源端服务器状态
    unavailable：环境校验不通过
    waiting：等待
    initialize：初始化
    replicate：复制
    syncing：持续同步
    stopping：暂停中
    stopped：已暂停
    skipping：跳过中
    deleting：删除中
    clearing: 清理快照资源中
    cleared：清理快照资源完成
    clearfailed：清理快照资源失败
    premigready：迁移演练就绪
    premiging：迁移演练中
    premiged：迁移演练完成
    premigfailed：迁移演练失败
    cloning：等待克隆完成
    cutovering：启动目的端中
    finished：启动目的端完成
    error：错误
  --system_dir
    optional    string    body    系统目录
    Windows场景必选，否则无法通过后续环境检查
  --system_services
    optional    boolean    body    是否存在不正常服务
    Windows场景必选，否则无法通过后续环境检查
  --volume_groups.[N].components
    optional    string    body    Pv信息
  --volume_groups.[N].free_size
    optional    integer    body    剩余空间
  --volume_groups.[N].logical_volumes.[N].block_count
    optional    integer    body    块数量
  --volume_groups.[N].logical_volumes.[N].block_size
    optional    integer    body    块大小
  --volume_groups.[N].logical_volumes.[N].device_use
    optional    string    body    分区类型
    无强约束，可为空值，常见取值如下
    NORMAL：平常
    OS：系统设备
    BOOT：BOOT设备
    VOLUME_GROUP：VolumeGroup组成设备
    BTRFS：BTRFS组成设备
  --volume_groups.[N].logical_volumes.[N].file_system
    optional    string    body    文件系统
  --volume_groups.[N].logical_volumes.[N].free_size
    optional    integer    body    剩余空间
  --volume_groups.[N].logical_volumes.[N].inode_nums
    optional    integer    body    inode节点数量
  --volume_groups.[N].logical_volumes.[N].inode_size
    optional    integer    body    inode数量
  --volume_groups.[N].logical_volumes.[N].mount_point
    optional    string    body    挂载点
  --volume_groups.[N].logical_volumes.[N].name
    optional    string    body    名称
  --volume_groups.[N].logical_volumes.[N].size
    optional    integer    body    大小
  --volume_groups.[N].logical_volumes.[N].used_size
    optional    integer    body    使用大小
  --volume_groups.[N].name
    optional    string    body    名称
  --volume_groups.[N].size
    optional    integer    body    大小
```

## 请求示例

1. 执行 `hcloud SMS RegisterServer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMS RegisterServer --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "account_rights": true,
    "agent_version": "value",
    "boot_loader": "value",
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
    "cpu_quantity": 1,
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
    "domain_id": "value",
    "driver_files": true,
    "firmware": "value",
    "has_rsync": true,
    "has_tc": true,
    "hostname": "value",
    "id": "value",
    "io_read_wait": 1,
    "ip": "value",
    "ipv6": "value",
    "kernel_version": "value",
    "linux_block_check": "value",
    "memory": 1,
    "migration_cycle": "value",
    "name": "value",
    "networks": [
      {
        "gateway": "value",
        "id": "value",
        "ip": "value",
        "ipv6": "value",
        "mac": "value",
        "mtu": 1,
        "name": "value",
        "netmask": "value"
      }
    ],
    "oem_system": true,
    "os_type": "value",
    "os_version": "value",
    "paravirtualization": true,
    "platform": "value",
    "raw_devices": "value",
    "start_type": "value",
    "state": "value",
    "system_dir": "value",
    "system_services": true,
    "volume_groups": [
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
  }
}
```

```bash
hcloud SMS RegisterServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    源端ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "xxxxxxxxxxxxxxxxxxxxxxxx00000001"
}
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
