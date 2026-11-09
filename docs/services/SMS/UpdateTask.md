# UpdateTask

更新指定ID的迁移任务

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`PUT /v3/tasks/{{task_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --task_id
    required    string    path    迁移任务ID
  --clone_server.clone_error
    optional    string    body    克隆错误信息
  --clone_server.clone_state
    optional    string    body    克隆状态
    NOT_READY: 未准备好
    READY: 就绪
    PREPARING: 准备创建中
    CREATING: 创建中
    ERROR: 克隆错误
    FINISHED: 克隆结束
  --clone_server.error_msg
    optional    string    body    克隆错误信息描述
  --clone_server.name
    optional    string    body    克隆虚拟机的名称
  --clone_server.vm_id
    optional    string    body    克隆服务器ID
  --cutovered_snapshot_ids
    optional    string    body    割接的快照ID
  --enterprise_project
    optional    string    body    企业项目ID
  --exist_server
    optional    boolean    body    目的端服务器是否存在。true代表已有目的端服务器，false代表需要新建目的端服务器
  --image_disk_id
    optional    string    body    目的端服务器镜像代理磁盘ID
  --migration_ip
    optional    string    body    目的端服务器的IP地址。
    公网迁移时请填写弹性IP地址
    专线迁移时请填写私有IP地址
    如果use_ipv6是true，则需要满足ipv6的格式，如果use_ipv6是false，则需要满足ipv4的格式
  --name
    optional    string    body    任务名称（用户自定义）
    仅由中文字符、下划线、短横线、数字、英文大小写字母组成
  --project_id
    optional    string    body    目的端服务器所在项目ID
  --project_name
    optional    string    body    目的端服务器所在项目名称
  --region_id
    optional    string    body    目的端服务器的区域ID
  --region_name
    optional    string    body    目的端服务器的区域名称
  --snapshot_ids
    optional    string    body    目的端的快照ID，id之间";"分隔
  --speed_limit
    optional    integer    body    限制迁移速率，单位：Mbps
  --target_disk_ids
    optional    string    body    目的端服务器磁盘ID数组，用空格分隔，单个id长度不超过255
  --target_server.account_rights
    optional    boolean    body    Windows必选，权限是否满足要求
  --target_server.boot_loader
    optional    string    body    Linux必选，系统引导类型，BOOT_LOADER(GRUB/LILO)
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
  --target_server.cpu_quantity
    optional    integer    body    CPU个数，单位vCPU
  --target_server.cutovered_snapshot_ids
    optional    string    body    目的端回滚快照ID
  --target_server.disks.[N].device_use
    optional    string    body    判断是普通分区，启动分区还是系统分区
    BOOT：BOOT设备
    OS：系统设备
    NORMAL:平常
  --target_server.disks.[N].disk_id
    optional    string    body    磁盘ID
  --target_server.disks.[N].disk_index
    optional    string    body    磁盘索引
  --target_server.disks.[N].id
    optional    integer    body    磁盘标识ID
  --target_server.disks.[N].name
    optional    string    body    磁盘名称
  --target_server.disks.[N].os_disk
    optional    boolean    body    是否为系统盘
  --target_server.disks.[N].partition_style
    optional    string    body    磁盘的分区类型，添加源端时源端磁盘必选
    MBR：mbr格式
    GPT：gpt格式
  --target_server.disks.[N].physical_volumes.[N].device_use
    optional    string    body    分区类型
    NORMAL:平常
    OS：系统设备
    BOOT：BOOT设备
  --target_server.disks.[N].physical_volumes.[N].file_system
    optional    string    body    文件系统
  --target_server.disks.[N].physical_volumes.[N].free_size
    optional    integer    body    分区空闲大小
  --target_server.disks.[N].physical_volumes.[N].id
    optional    integer    body    逻辑卷ID
  --target_server.disks.[N].physical_volumes.[N].index
    optional    integer    body    编号
  --target_server.disks.[N].physical_volumes.[N].mount_point
    optional    string    body    挂载点
  --target_server.disks.[N].physical_volumes.[N].name
    optional    string    body    名称
  --target_server.disks.[N].physical_volumes.[N].relation_name
    optional    string    body    Linux系统 目的端ECS中与源端关联的磁盘名称
  --target_server.disks.[N].physical_volumes.[N].size
    optional    integer    body    大小
  --target_server.disks.[N].physical_volumes.[N].used_size
    optional    integer    body    使用大小
  --target_server.disks.[N].physical_volumes.[N].uuid
    optional    string    body    uuid
  --target_server.disks.[N].relation_name
    optional    string    body    Linux系统 目的端ECS中与源端关联的磁盘名称
  --target_server.disks.[N].size
    optional    integer    body    大小
  --target_server.disks.[N].used_size
    optional    integer    body    已使用大小
  --target_server.domain_id
    optional    string    body    租户的domainId
  --target_server.driver_files
    optional    boolean    body    Windows 必选，是否缺少驱动文件
  --target_server.firmware
    optional    string    body    服务器启动类型，如BIOS或者UEFI
  --target_server.flavor
    optional    string    body    目的端服务器的规格
  --target_server.has_rsync
    optional    boolean    body    是否安装rsync组件，Linux系统此参数为必选
  --target_server.hostname
    optional    string    body    主机名，注册源端必选，更新非必选
  --target_server.id
    optional    string    body    服务器在SMS数据库中的ID
  --target_server.image_disk_id
    optional    string    body    目的端代理镜像磁盘ID
  --target_server.ip
    optional    string    body    服务器IP，注册源端时必选，更新非必选
  --target_server.memory
    optional    integer    body    内存大小，单位MB
  --target_server.name
    optional    string    body    用来区分不同服务器的名称
  --target_server.networks.[N].gateway
    optional    string    body    网关
  --target_server.networks.[N].id
    optional    string    body    数据库ID
  --target_server.networks.[N].ip
    optional    string    body    该网卡绑定的IP
  --target_server.networks.[N].ipv6
    optional    string    body    IPv6地址
  --target_server.networks.[N].mac
    optional    string    body    列表中第一个Mac地址必须非空
  --target_server.networks.[N].mtu
    optional    integer    body    Linux必选，网卡的MTU
  --target_server.networks.[N].name
    optional    string    body    网卡的名称
  --target_server.networks.[N].netmask
    optional    string    body    掩码
  --target_server.os_type
    optional    string    body    服务器的OS类型，分为Windows和Linux，注册必选，更新非必选
  --target_server.os_version
    optional    string    body    操作系统版本，注册必选，更新非必选
  --target_server.paravirtualization
    optional    boolean    body    Linux场景必选，源端是否是半虚拟化
  --target_server.raw_devices
    optional    string    body    Linux必选，裸设备列表
  --target_server.snapshot_ids
    optional    string    body    目的端快照ID
  --target_server.system_dir
    optional    string    body    Windows必选，系统目录
  --target_server.system_services
    optional    boolean    body    Windows必选，是否存在不正常服务
  --target_server.vm_id
    optional    string    body    目的端服务器ID，自动创建虚拟机不需要这个参数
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
  --type
    optional    string    body    任务类型，创建时必选，更新时可选
    MIGRATE_FILE:文件级迁移
    MIGRATE_BLOCK:块级迁移
  --use_ipv6
    optional    boolean    body    目的端服务器的IP地址是否使用ipv6
  --use_public_ip
    optional    boolean    body    是否为公网
  --vm_template_id
    optional    string    body    模板ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SMS UpdateTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMS UpdateTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SMS UpdateTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001"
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
