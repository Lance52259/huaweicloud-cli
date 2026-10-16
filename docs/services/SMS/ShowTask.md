# ShowTask

查询指定ID的迁移任务。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`GET /v3/tasks/{{task_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    迁移任务ID
```

## 请求示例

```bash
hcloud SMS ShowTask --cli-profile=profileName --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    任务名称（用户自定义）
  type
    string    任务类型，创建时必选，更新时可选
    MIGRATE_FILE:文件级迁移
    MIGRATE_BLOCK:块级迁移
  os_type
    string    操作系统类型，分为WINDOWS和LINUX，创建时必选，更新时可选
  id
    string    迁移任务ID
  priority
    integer    进程优先级
    
    0：低
    
    1：标准（默认）
    
    2：高
  speed_limit
    integer    迁移限速
  region_id
    string    目的端服务器的区域ID
  start_target_server
    boolean    迁移完成后是否启动目的端服务器
    
    true：启动
    
    false：停止
  enterprise_project_id
    string    企业项目ID
  migration_ip
    string    目的端服务器的IP地址。
    
    公网迁移时请填写弹性IP地址
    
    专线迁移时请填写私有IP地址
  region_name
    string    目的端服务器的区域名称
  project_name
    string    目的端服务器所在项目名称
  project_id
    string    目的端服务器所在项目ID
  vm_template_id
    string    模板ID
  source_server.id
    string    源端在SMS数据库中的ID
  source_server.ip
    string    源端服务器ip，注册源端时必选，更新非必选
  source_server.name
    string    用来区分不同源端服务器的名称
  source_server.os_type
    string    源端服务器的OS类型，分为Windows和Linux，注册必选，更新非必选
  source_server.os_version
    string    操作系统版本，注册必选，更新非必选
  source_server.oem_system
    boolean    是否是OEM操作系统(Windows)
  source_server.state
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
  source_server.migration_cycle
    string    迁移周期
    cutovering:启动目的端中
    cutovered:启动目的端完成
    checking:检查中
    setting:设置中
    replicating:复制中
    syncing:同步中
  target_server.id
    string    目的端在SMS数据库中的ID
  target_server.vm_id
    string    目的端服务器ID，自动创建虚拟机不需要这个参数
  target_server.name
    string    目的端服务器的名称
  target_server.ip
    string    目的端服务器IP
  target_server.os_type
    string    源端服务器的OS类型，分为Windows和Linux，注册必选，更新非必选
  target_server.os_version
    string    操作系统版本，注册必选，更新非必选
  target_server.system_dir
    string    Windows必选，系统目录
  target_server.disks.[N].id
    integer    磁盘标识ID
  target_server.disks.[N].device_use
    string    判断是普通分区，启动分区还是系统分区
    BOOT：BOOT设备
    OS：系统设备
    NORMAL:平常
  target_server.disks.[N].disk_id
    string    磁盘ID
  target_server.disks.[N].name
    string    磁盘名称
  target_server.disks.[N].physical_volumes.[N].id
    integer    逻辑卷ID
  target_server.disks.[N].physical_volumes.[N].device_use
    string    分区类型
    NORMAL:平常
    OS：系统设备
    BOOT：BOOT设备
  target_server.disks.[N].physical_volumes.[N].file_system
    string    文件系统
  target_server.disks.[N].physical_volumes.[N].index
    integer    编号
  target_server.disks.[N].physical_volumes.[N].mount_point
    string    挂载点
  target_server.disks.[N].physical_volumes.[N].name
    string    名称
  target_server.disks.[N].physical_volumes.[N].size
    integer    大小
  target_server.disks.[N].physical_volumes.[N].used_size
    integer    使用大小
  target_server.disks.[N].physical_volumes.[N].uuid
    string    uuid
  target_server.disks.[N].physical_volumes.[N].relation_name
    string    Linux系统 目的端ECS中与源端关联的磁盘名称
  target_server.disks.[N].physical_volumes.[N].free_size
    integer    分区空闲大小
  target_server.disks.[N].size
    integer    大小
  target_server.disks.[N].used_size
    integer    已使用大小
  target_server.disks.[N].disk_index
    string    磁盘索引
  target_server.disks.[N].os_disk
    boolean    是否为系统盘
  target_server.disks.[N].partition_style
    string    磁盘的分区类型，添加源端时源端磁盘必选
    MBR：mbr格式
    GPT：gpt格式
  target_server.disks.[N].relation_name
    string    Linux系统 目的端ECS中与源端关联的磁盘名称
  target_server.volume_groups.[N].components
    string    Pv信息
  target_server.volume_groups.[N].free_size
    integer    剩余空间
  target_server.volume_groups.[N].logical_volumes.[N].block_count
    integer    块数量
  target_server.volume_groups.[N].logical_volumes.[N].block_size
    integer    块大小
  target_server.volume_groups.[N].logical_volumes.[N].file_system
    string    文件系统
  target_server.volume_groups.[N].logical_volumes.[N].inode_size
    integer    inode数量
  target_server.volume_groups.[N].logical_volumes.[N].inode_nums
    integer    inode节点数量
  target_server.volume_groups.[N].logical_volumes.[N].device_use
    string    分区类型
    无强约束，可为空值，常见取值如下
    NORMAL：平常
    OS：系统设备
    BOOT：BOOT设备
    VOLUME_GROUP：VolumeGroup组成设备
    BTRFS：BTRFS组成设备
  target_server.volume_groups.[N].logical_volumes.[N].mount_point
    string    挂载点
  target_server.volume_groups.[N].logical_volumes.[N].name
    string    名称
  target_server.volume_groups.[N].logical_volumes.[N].size
    integer    大小
  target_server.volume_groups.[N].logical_volumes.[N].used_size
    integer    使用大小
  target_server.volume_groups.[N].logical_volumes.[N].free_size
    integer    剩余空间
  target_server.volume_groups.[N].name
    string    名称
  target_server.volume_groups.[N].size
    integer    大小
  target_server.btrfs_list.[N]
    array<string>    Linux 必选，源端的Btrfs信息。如果源端不存在Btrfs，则为[]
  target_server.image_disk_id
    string    目的端代理镜像磁盘ID
  target_server.cutovered_snapshot_ids
    string    目的端回滚快照ID
  state
    string    迁移任务状态
    READY: 准备就绪
    RUNNING: 迁移中
    SYNCING: 同步中
    MIGRATE_SUCCESS: 迁移成功
    SYNC_SUCCESS: 同步成功
    MIGRATE_FAIL: 失败
    SYNC_FAIL: 同步失败
    ABORTING: 中止中
    ABORT: 中止
    SKIPPING: 跳过中
    DELETING: 删除中
    RESETING: 回滚中
  estimate_complete_time
    integer    预估完成时间
  connected
    boolean    连接状态
  create_date
    integer    任务创建时间
  start_date
    integer    任务开始时间
  finish_date
    integer    任务结束时间
  migrate_speed
    number    迁移速率，单位：Mbit/s
  compress_rate
    number    压缩率
  error_json
    string    错误信息
  total_time
    integer    任务总耗时
  float_ip
    string    暂时保留float,兼容现网老版本的SMS-Agent
  remain_seconds
    integer    迁移剩余时间（秒）
  target_snapshot_id
    string    目的端的快照ID
  clone_server.vm_id
    string    克隆服务器ID
  clone_server.name
    string    克隆虚拟机的名称
  clone_server.clone_error
    string    克隆错误信息
  clone_server.clone_state
    string    克隆状态
    NOT_READY: 未准备好
    READY: 就绪
    PREPARING: 准备创建中
    CREATING: 创建中
    ERROR: 克隆错误
    FINISHED: 克隆结束
  clone_server.error_msg
    string    克隆错误信息描述
  sub_tasks.[N].id
    integer    子任务ID
  sub_tasks.[N].name
    string    子任务名称
  sub_tasks.[N].progress
    integer    子任务的进度，取值为0-100之间的整数
  sub_tasks.[N].start_date
    integer    子任务开始时间
  sub_tasks.[N].end_date
    integer    子任务结束时间（如果子任务还没有结束，则为空）
  sub_tasks.[N].migrate_speed
    number    迁移速率，Mbit/s
  sub_tasks.[N].user_op
    string    触发子任务的用户操作名称
  sub_tasks.[N].process_trace
    string    迁移或同步时，具体的迁移详情
  network_check_info.domain_connectivity
    boolean    域名连通性
  network_check_info.destination_connectivity
    boolean    目的端连通性
  network_check_info.network_delay
    number    网络时延（ms）
  network_check_info.network_jitter
    number    网络抖动（ms）
  network_check_info.migration_speed
    number    带宽速率（Mbit/s）
  network_check_info.loss_percentage
    number    丢包率（%）
  network_check_info.cpu_usage
    number    CPU占用率（%）
  network_check_info.mem_usage
    number    内存占用率（%）
  network_check_info.evaluation_result
    string    评估结果
  total_cpu_usage
    number    主机的CPU使用率，单位是百分比
  agent_cpu_usage
    number    Agent的CPU使用率，单位是百分比
  total_mem_usage
    number    主机的内存使用值，单位是MB
  agent_mem_usage
    number    Agent的内存使用值，单位是MB
  total_disk_io
    number    主机的磁盘I/O值，单位是Mbit/s
  agent_disk_io
    number    Agent的磁盘I/O值，单位是Mbit/s
  need_migration_test
    boolean    是否开启迁移演练
  subtask_info
    string    当前子任务及进度
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "clone_server": null,
  "create_date": 1598435778000,
  "error_json": "",
  "estimate_complete_time": null,
  "finish_date": null,
  "float_ip": null,
  "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
  "migrate_speed": 0,
  "migration_ip": null,
  "name": "MigrationTask",
  "os_type": "WINDOWS",
  "priority": 1,
  "project_id": "xxxxxxxxxxxxxxxxxxxxxxxx00000001",
  "project_name": "project name",
  "region_id": "region id",
  "region_name": "region name",
  "source_server": {
    "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
    "ip": "192.168.0.154",
    "migration_cycle": "replicating",
    "name": "name-win16",
    "oem_system": false,
    "os_type": "WINDOWS",
    "os_version": "WINDOWS2016_64BIT",
    "state": "initialize"
  },
  "speed_limit": 0,
  "start_date": 1598435784000,
  "start_target_server": true,
  "state": "RUNNING",
  "sub_tasks": [
    {
      "end_date": null,
      "id": 7278,
      "name": "CREATE_CLOUD_SERVER",
      "process_trace": null,
      "progress": 0,
      "start_date": 1598435802000,
      "user_op": "REPLICATE"
    },
    {
      "end_date": null,
      "id": 7279,
      "name": "SSL_CONFIG",
      "process_trace": null,
      "progress": 0,
      "start_date": null,
      "user_op": "REPLICATE"
    },
    {
      "end_date": null,
      "id": 7280,
      "name": "ATTACH_AGENT_IMAGE",
      "process_trace": null,
      "progress": 0,
      "start_date": null,
      "user_op": "REPLICATE"
    },
    {
      "end_date": null,
      "id": 7281,
      "name": "FORMAT_DISK_WINDOWS",
      "process_trace": null,
      "progress": 0,
      "start_date": null,
      "user_op": "REPLICATE"
    },
    {
      "end_date": null,
      "id": 7282,
      "name": "MIGRATE_WINDOWS_BLOCK",
      "process_trace": null,
      "progress": 0,
      "start_date": null,
      "user_op": "REPLICATE"
    }
  ],
  "target_server": {
    "cutovered_snapshot_ids": null,
    "disks": [
      {
        "device_use": "OS",
        "disk_id": "0",
        "disk_index": "0",
        "id": 88008,
        "name": "Disk 1",
        "os_disk": true,
        "partition_style": "MBR",
        "physical_volumes": [
          {
            "device_use": "BOOT",
            "file_system": "NTFS",
            "free_size": 114012160,
            "id": 135055,
            "index": 1,
            "mount_point": null,
            "name": "Z:",
            "relation_name": null,
            "size": 524288000,
            "used_size": 410275840,
            "uuid": "\\\\?\\Volume{586b7157-0000-0000-0000-100000000000}\\"
          },
          {
            "device_use": "OS",
            "file_system": "NTFS",
            "free_size": 19252985856,
            "id": 135056,
            "index": 2,
            "mount_point": null,
            "name": "Y:",
            "relation_name": null,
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
    "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
    "image_disk_id": null,
    "ip": null,
    "name": "",
    "os_type": "WINDOWS",
    "os_version": "WINDOWS2016_64BIT",
    "system_dir": "Y:\\Windows\\System32",
    "vm_id": "",
    "volume_groups": []
  },
  "total_time": 115,
  "type": "MIGRATE_BLOCK",
  "vm_template_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001"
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
