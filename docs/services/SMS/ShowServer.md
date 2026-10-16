# ShowServer

迁移Agent将源端服务器信息上报到主机迁移服务后，主机迁移服务会对迁移的可行性进行检测，该接口返回源端服务器的基本信息和检查结果。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`GET /v3/sources/{{source_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --source_id
    required    string    path    源端服务器在主机迁移服务中的ID
```

## 请求示例

```bash
hcloud SMS ShowServer --cli-profile=profileName --source_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    源端服务器ID
  ip
    string    源端服务器的IP
  name
    string    用来区分不同源端服务器的名称
  hostname
    string    源端主机名，注册源端必选，更新非必选
  enterprise_project_id
    string    企业项目ID
  add_date
    integer    源端服务器注册的时间
  os_type
    string    源端服务器的OS类型，分为Windows和Linux，注册必选，更新非必选
  os_version
    string    操作系统版本，注册必选，更新非必选
  oem_system
    boolean    是否是OEM操作系统(Windows)
  state
    string    源端服务器状态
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
    premiged：迁移演练完成
    premigfailed：迁移演练失败
    cloning：等待克隆完成
    cutovering：启动目的端中
    finished：启动目的端完成
    error：错误
  connected
    boolean    与Agent连接状态
  firmware
    string    源端服务器启动类型，如BIOS或者UEFI
  init_target_server.disks.[N].name
    string    磁盘名称
  init_target_server.disks.[N].size
    integer    磁盘大小，单位：字节
  init_target_server.disks.[N].device_use
    string    磁盘的作用
    BOOT：BOOT设备
    OS：系统设备
    NORMAL:平常
  init_target_server.disks.[N].used_size
    integer    磁盘已使用大小，以字节为单位
  init_target_server.disks.[N].physical_volumes.[N].device_use
    string    分区类型，普通分区，启动分区，系统分区
  init_target_server.disks.[N].physical_volumes.[N].file_system
    string    文件系统类型
  init_target_server.disks.[N].physical_volumes.[N].index
    integer    顺序
  init_target_server.disks.[N].physical_volumes.[N].mount_point
    string    挂载点
  init_target_server.disks.[N].physical_volumes.[N].name
    string    名称，windows表示盘符，Linux表示设备号
  init_target_server.disks.[N].physical_volumes.[N].size
    integer    大小
  init_target_server.disks.[N].physical_volumes.[N].inode_size
    integer    inode数量
  init_target_server.disks.[N].physical_volumes.[N].used_size
    integer    使用大小
  init_target_server.disks.[N].physical_volumes.[N].uuid
    string    GUID，可从源端查询
  init_target_server.volume_groups.[N].components
    string    Pv信息
  init_target_server.volume_groups.[N].free_size
    integer    剩余空间
  init_target_server.volume_groups.[N].logical_volumes.[N].block_count
    integer    块数量
  init_target_server.volume_groups.[N].logical_volumes.[N].block_size
    integer    块大小
  init_target_server.volume_groups.[N].logical_volumes.[N].file_system
    string    文件系统
  init_target_server.volume_groups.[N].logical_volumes.[N].inode_size
    integer    inode数量
  init_target_server.volume_groups.[N].logical_volumes.[N].inode_nums
    integer    inode节点数量
  init_target_server.volume_groups.[N].logical_volumes.[N].device_use
    string    分区类型
    无强约束，可为空值，常见取值如下
    NORMAL：平常
    OS：系统设备
    BOOT：BOOT设备
    VOLUME_GROUP：VolumeGroup组成设备
    BTRFS：BTRFS组成设备
  init_target_server.volume_groups.[N].logical_volumes.[N].mount_point
    string    挂载点
  init_target_server.volume_groups.[N].logical_volumes.[N].name
    string    名称
  init_target_server.volume_groups.[N].logical_volumes.[N].size
    integer    大小
  init_target_server.volume_groups.[N].logical_volumes.[N].used_size
    integer    使用大小
  init_target_server.volume_groups.[N].logical_volumes.[N].free_size
    integer    剩余空间
  init_target_server.volume_groups.[N].name
    string    名称
  init_target_server.volume_groups.[N].size
    integer    大小
  cpu_quantity
    integer    源端CPU核心数
  memory
    integer    源端服务器物理内存大小，单位MB
  current_task.id
    string    任务ID
  current_task.name
    string    任务名称
  current_task.type
    string    迁移项目类型
    MIGRATE_BLOCK:块级迁移
    MIGRATE_FILE:文件级迁移
  current_task.state
    string    任务状态
  current_task.start_date
    integer    开始时间
  current_task.speed_limit
    integer    限速
  current_task.migrate_speed
    number    迁移速率
  current_task.start_target_server
    boolean    是否启动虚拟机
  current_task.vm_template_id
    string    虚拟机模板ID
  current_task.region_id
    string    region_id
  current_task.project_name
    string    项目名称
  current_task.project_id
    string    项目ID
  current_task.target_server.vm_id
    string    目的端服务器ID
  current_task.target_server.name
    string    目的端服务器名称
  current_task.log_collect_status
    string    日志收集状态
    INIT:就绪
    UPLOADING:上传中
    UPLOAD_FAIL:上传失败
    UPLOADED:已上传
  current_task.exist_server
    boolean    是否使用已有虚拟机
  current_task.use_public_ip
    boolean    是否使用公网IP
  current_task.clone_server.vm_id
    string    克隆服务器ID
  current_task.clone_server.name
    string    克隆虚拟机的名称
  current_task.clone_server.clone_error
    string    克隆错误信息
  current_task.clone_server.clone_state
    string    克隆状态
    NOT_READY: 未准备好
    READY: 就绪
    PREPARING: 准备创建中
    CREATING: 创建中
    ERROR: 克隆错误
    FINISHED: 克隆结束
  current_task.clone_server.error_msg
    string    克隆错误信息描述
  current_task.subtask_info
    string    当前子任务及进度
  disks.[N].name
    string    磁盘名称
  disks.[N].partition_style
    string    磁盘的分区类型，添加源端时源端磁盘必选，否则无法通过后续环境检查
    （非枚举数据，来源于EVS服务）
    常见类型如：MBR：主启动记录分区，GPT：Guid Partition Table，全局分区表。
    详细类型请参考EVS服务API文档中“MBR和GPT分区形式有何区别”部分描述
  disks.[N].device_use
    string    磁盘类型。
    无强约束，可为空值，常见取值如下
    NORMAL：平常
    OS：系统设备
    BOOT：BOOT设备
    VOLUME_GROUP：VolumeGroup组成设备
    BTRFS：BTRFS组成设备
  disks.[N].size
    integer    磁盘总大小，以字节为单位
  disks.[N].used_size
    integer    磁盘已使用大小，以字节为单位
  disks.[N].physical_volumes.[N].device_use
    string    磁盘类型。
    无强约束，可为空值，常见取值如下
    NORMAL：平常
    OS：系统设备
    BOOT：BOOT设备
    VOLUME_GROUP：VolumeGroup组成设备
    BTRFS：BTRFS组成设备
  disks.[N].physical_volumes.[N].file_system
    string    文件系统类型
  disks.[N].physical_volumes.[N].index
    integer    顺序
  disks.[N].physical_volumes.[N].mount_point
    string    挂载点
  disks.[N].physical_volumes.[N].name
    string    名称，windows表示盘符，Linux表示设备号
  disks.[N].physical_volumes.[N].size
    integer    大小
  disks.[N].physical_volumes.[N].used_size
    integer    使用大小
  disks.[N].physical_volumes.[N].inode_size
    integer    inode数量
  disks.[N].physical_volumes.[N].inode_nums
    integer    inode节点数量
  disks.[N].physical_volumes.[N].uuid
    string    GUID，可从源端查询
  disks.[N].physical_volumes.[N].size_per_cluster
    integer    每个cluster大小
  disks.[N].os_disk
    boolean    是否为系统盘
  disks.[N].relation_name
    string    Linux系统 目的端ECS中与源端关联的磁盘名称
  disks.[N].inode_size
    integer    inode大小
  volume_groups.[N].components
    string    Pv信息
  volume_groups.[N].free_size
    integer    剩余空间
  volume_groups.[N].logical_volumes.[N].block_count
    integer    块数量
  volume_groups.[N].logical_volumes.[N].block_size
    integer    块大小
  volume_groups.[N].logical_volumes.[N].file_system
    string    文件系统
  volume_groups.[N].logical_volumes.[N].inode_size
    integer    inode数量
  volume_groups.[N].logical_volumes.[N].inode_nums
    integer    inode节点数量
  volume_groups.[N].logical_volumes.[N].device_use
    string    分区类型
    无强约束，可为空值，常见取值如下
    NORMAL：平常
    OS：系统设备
    BOOT：BOOT设备
    VOLUME_GROUP：VolumeGroup组成设备
    BTRFS：BTRFS组成设备
  volume_groups.[N].logical_volumes.[N].mount_point
    string    挂载点
  volume_groups.[N].logical_volumes.[N].name
    string    名称
  volume_groups.[N].logical_volumes.[N].size
    integer    大小
  volume_groups.[N].logical_volumes.[N].used_size
    integer    使用大小
  volume_groups.[N].logical_volumes.[N].free_size
    integer    剩余空间
  volume_groups.[N].name
    string    名称
  volume_groups.[N].size
    integer    大小
  btrfs_list.[N].name
    string    文件系统名称
  btrfs_list.[N].label
    string    文件系统标签，若无标签为空字符串
  btrfs_list.[N].uuid
    string    文件系统的uuid
  btrfs_list.[N].device
    string    btrfs包含的设备名称
  btrfs_list.[N].size
    integer    文件系统数据占用大小
  btrfs_list.[N].nodesize
    integer    btrfs节点大小
  btrfs_list.[N].sectorsize
    integer    扇区大小
  btrfs_list.[N].data_profile
    string    数据配置（RAD）
  btrfs_list.[N].system_profile
    string    文件系统配置（RAD）
  btrfs_list.[N].metadata_profile
    string    元数据配置（RAD）
  btrfs_list.[N].global_reserve1
    string    Btrfs文件系统信息
  btrfs_list.[N].g_vol_used_size
    integer    Btrfs卷已使用空间大小
  btrfs_list.[N].default_subvolid
    string    默认子卷ID
  btrfs_list.[N].default_subvol_name
    string    默认子卷名称
  btrfs_list.[N].default_subvol_mountpath
    string    默认子卷挂载路径/BTRFS文件系统的挂载路径
  btrfs_list.[N].subvolumn.[N].uuid
    string    父卷的uuid
  btrfs_list.[N].subvolumn.[N].is_snapshot
    string    子卷是否为快照
  btrfs_list.[N].subvolumn.[N].subvol_id
    string    子卷的ID
  btrfs_list.[N].subvolumn.[N].parent_id
    string    父卷ID
  btrfs_list.[N].subvolumn.[N].subvol_name
    string    子卷的名称
  btrfs_list.[N].subvolumn.[N].subvol_mount_path
    string    子卷的挂载路径
  networks.[N].name
    string    网卡的名称
  networks.[N].ip
    string    该网卡绑定的IP
  networks.[N].ipv6
    string    IPv6地址
  networks.[N].netmask
    string    掩码
  networks.[N].gateway
    string    网关
  networks.[N].mtu
    integer    Linux必选，网卡的MTU
  networks.[N].mac
    string    列表中第一个Mac地址必须非空
  networks.[N].id
    string    数据库ID
  checks.[N].id
    integer    该检查项的ID
  checks.[N].params.[N]
    array<string>    参数
  checks.[N].name
    string    检查项名称
  checks.[N].result
    string    检查结果
    OK：检查通过
    WARN：警告
    ERROR:检查不通过
  checks.[N].error_code
    string    检查不通过的错误码
  checks.[N].error_or_warn
    string    检查的错误或者警告
  checks.[N].error_params
    string    检查不通过的错误参数
  migration_cycle
    string    迁移周期
    cutovering:启动目的端中
    cutovered:启动目的端完成
    checking:检查中
    setting:设置中
    replicating:复制中
    syncing:同步中
  state_action_time
    integer    源端状态（state）上次发生变化的时间戳
  replicatesize
    integer    已经完成迁移的大小（B）
  totalsize
    integer    需要迁移的数据量总大小（B）
  last_visit_time
    integer    agent上一次连接状态发生变化的时间戳
  stage_action_time
    integer    迁移周期（migration_cycle）上一次变化的时间戳
  agent_version
    string    Agent版本信息
  has_tc
    boolean    是否安装tc组件，Linux系统此参数为必选
  start_type
    string    启动方式
    可以取值MANUAL、AUTO或者空，不进行校验。
    默认值取值MANUAL，其余则表示从MGC平台启动
```

## 输出示例

### 成功响应示例（HTTP 200）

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
