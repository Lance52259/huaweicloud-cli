# CreateTask

根据源端服务器创建一个迁移任务。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`POST /v3/tasks`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --name
    required    string    body    任务名称，只能由中文字符、英文字母、数字、下划线、短横线组成
  --project_id
    required    string    body    项目ID
  --project_name
    required    string    body    项目名称
  --region_id
    required    string    body    region ID
  --region_name
    required    string    body    region的名称
  --source_server.id
    required    string    body    源端服务器ID
  --target_server.name
    required    string    body    名称
  --target_server.vm_id
    required    string    body    虚拟机ID
  --type
    required    string    body    任务类型
    MIGRATE_FILE:文件级迁移
    MIGRATE_BLOCK:块级迁移
  --auto_start
    optional    boolean    body    是否自动启动
  --clonevm_template_id
    optional    string    body    克隆服务器模板ID
  --exist_server
    optional    boolean    body    是否存在服务，如果存在，则创建任务
  --is_need_consistency_check
    optional    boolean    body    是否进行一致性校验
  --migration_ip
    optional    string    body    迁移IP，如果是自动创建虚拟机，不需要此参数。
    use_ipv6是false时，migration_ip应满足ipv4的格式标准；use_ipv6是true时，migration_ip应满足ipv6的格式标准。
  --need_migration_test
    optional    boolean    body    是否开启迁移演练
  --os_type
    optional    string    body    操作系统类型
    WINDOWS:Windows系统类型
    LINUX:Linux系统类型
  --over_speed_threshold
    optional    number    body    停止迁移的超速阈值。 是一个迁移速率的保护机制，超出该阈值会停止任务。它主要用于控制迁移过程中资源（特别是网络带宽）的消耗，确保系统的整体性能不受单一迁移任务影响 单位是百分比
  --priority
    optional    integer    body    优先级。默认为1
  --speed_limit
    optional    integer    body    迁移速率限制值
  --start_network_check
    optional    boolean    body    是否开启网络检测
  --start_target_server
    optional    boolean    body    迁移后是否启动目的端虚拟机
  --syncing
    optional    boolean    body    复制或者同步后是否会继续持续同步，不添加则默认是false
  --target_server.btrfs_list.[N].data_profile
    optional    string    body    数据配置（RAD）
  --target_server.btrfs_list.[N].default_subvol_mountpath
    optional    string    body    默认子卷挂载路径/BTRFS文件系统的挂载路径
  --target_server.btrfs_list.[N].default_subvol_name
    optional    string    body    默认子卷名称
  --target_server.btrfs_list.[N].default_subvolid
    optional    string    body    默认子卷ID
  --target_server.btrfs_list.[N].device
    optional    string    body    btrfs包含的设备名称
  --target_server.btrfs_list.[N].g_vol_used_size
    optional    integer    body    Btrfs卷已使用空间大小
  --target_server.btrfs_list.[N].global_reserve1
    optional    string    body    Btrfs文件系统信息
  --target_server.btrfs_list.[N].label
    optional    string    body    文件系统标签，若无标签为空字符串
  --target_server.btrfs_list.[N].metadata_profile
    optional    string    body    元数据配置（RAD）
  --target_server.btrfs_list.[N].name
    optional    string    body    文件系统名称
  --target_server.btrfs_list.[N].nodesize
    optional    integer    body    btrfs节点大小
  --target_server.btrfs_list.[N].sectorsize
    optional    integer    body    扇区大小
  --target_server.btrfs_list.[N].size
    optional    integer    body    文件系统数据占用大小
  --target_server.btrfs_list.[N].subvolumn.[N].is_snapshot
    optional    string    body    子卷是否为快照
  --target_server.btrfs_list.[N].subvolumn.[N].parent_id
    optional    string    body    父卷ID
  --target_server.btrfs_list.[N].subvolumn.[N].subvol_id
    optional    string    body    子卷的ID
  --target_server.btrfs_list.[N].subvolumn.[N].subvol_mount_path
    optional    string    body    子卷的挂载路径
  --target_server.btrfs_list.[N].subvolumn.[N].subvol_name
    optional    string    body    子卷的名称
  --target_server.btrfs_list.[N].subvolumn.[N].uuid
    optional    string    body    父卷的uuid
  --target_server.btrfs_list.[N].system_profile
    optional    string    body    文件系统配置（RAD）
  --target_server.btrfs_list.[N].uuid
    optional    string    body    文件系统的uuid
  --target_server.disks.[N].device_use
    optional    string    body    磁盘类型，仅起提示作用，不作校验
    BOOT：BOOT所在磁盘
    OS：OS所在磁盘
    NORMAL：普通磁盘
  --target_server.disks.[N].disk_id
    optional    string    body    磁盘ID,自动创建虚拟机不用设置
  --target_server.disks.[N].name
    optional    string    body    名称，根据磁盘顺序设置为disk X
  --target_server.disks.[N].physical_volumes.[N].device_use
    optional    string    body    分区类型，普通分区，启动分区，系统分区
  --target_server.disks.[N].physical_volumes.[N].file_system
    optional    string    body    文件系统类型
  --target_server.disks.[N].physical_volumes.[N].index
    optional    integer    body    顺序
  --target_server.disks.[N].physical_volumes.[N].inode_size
    optional    integer    body    inode数量
  --target_server.disks.[N].physical_volumes.[N].mount_point
    optional    string    body    挂载点
  --target_server.disks.[N].physical_volumes.[N].name
    optional    string    body    名称，windows表示盘符，Linux表示设备号
  --target_server.disks.[N].physical_volumes.[N].size
    optional    integer    body    大小
  --target_server.disks.[N].physical_volumes.[N].used_size
    optional    integer    body    使用大小
  --target_server.disks.[N].physical_volumes.[N].uuid
    optional    string    body    GUID，可从源端查询
  --target_server.disks.[N].size
    optional    integer    body    大小
  --target_server.disks.[N].used_size
    optional    integer    body    使用大小
  --target_server.volume_groups.[N].components
    optional    string    body    Pv信息
  --target_server.volume_groups.[N].free_size
    optional    integer    body    剩余空间
  --target_server.volume_groups.[N].logical_volumes.[N].block_count
    optional    integer    body    块数量
  --target_server.volume_groups.[N].logical_volumes.[N].block_size
    optional    integer    body    块大小
  --target_server.volume_groups.[N].logical_volumes.[N].device_use
    optional    string    body    分区类型
    无强约束，可为空值，常见取值如下
    NORMAL：平常
    OS：系统设备
    BOOT：BOOT设备
    VOLUME_GROUP：VolumeGroup组成设备
    BTRFS：BTRFS组成设备
  --target_server.volume_groups.[N].logical_volumes.[N].file_system
    optional    string    body    文件系统
  --target_server.volume_groups.[N].logical_volumes.[N].free_size
    optional    integer    body    剩余空间
  --target_server.volume_groups.[N].logical_volumes.[N].inode_nums
    optional    integer    body    inode节点数量
  --target_server.volume_groups.[N].logical_volumes.[N].inode_size
    optional    integer    body    inode数量
  --target_server.volume_groups.[N].logical_volumes.[N].mount_point
    optional    string    body    挂载点
  --target_server.volume_groups.[N].logical_volumes.[N].name
    optional    string    body    名称
  --target_server.volume_groups.[N].logical_volumes.[N].size
    optional    integer    body    大小
  --target_server.volume_groups.[N].logical_volumes.[N].used_size
    optional    integer    body    使用大小
  --target_server.volume_groups.[N].name
    optional    string    body    名称
  --target_server.volume_groups.[N].size
    optional    integer    body    大小
  --use_ipv6
    optional    boolean    body    是否使用ipv6
  --use_public_ip
    optional    boolean    body    是否使用公网ip
  --vm_template_id
    optional    string    body    自动创建虚拟机使用模板
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SMS CreateTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMS CreateTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SMS CreateTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    创建成功返回的任务ID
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
