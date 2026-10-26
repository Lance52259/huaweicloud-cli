# ListServers

用户在源端安装并成功启动Agent后，Agent会将源端服务器信息注册在主机迁移服务中，调用该接口查询已注册的源端服务器列表信息。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`GET /v3/sources`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --connected
    optional    boolean    query    查询失去连接的源端
  --enterprise_project_id
    optional    string    query    需要查询的企业项目ID
  --id
    optional    string    query    源端服务器ID
  --ip
    optional    string    query    源端服务器IP地址
  --ipv6
    optional    string    query    源端服务器IPV6地址，优先使用IP进行查询
  --is_consistency_result_exist
    optional    boolean    query    是否存在一致性校验结果
  --limit
    optional    integer    query    每一页记录的源端服务器数量，0表示用默认值 200
  --migproject
    optional    string    query    迁移项目ID，填写该参数将查询迁移项目下的所有虚拟机
  --migration_cycle
    optional    string    query    checking:检查中
    setting:设置中
    replicating:复制中
    syncing:同步中
    cutovering:启动目的端中
    cutovered:启动目的端完成
  --name
    optional    string    query    源端服务器名称
  --offset
    optional    integer    query    偏移量，默认值0
  --state
    optional    string    query    源端服务器状态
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
  --vm_id
    optional    string    query    平台的克隆服务器id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SMS ListServers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMS ListServers --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SMS ListServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    符合查询条件的源端总数量，不受limit和offset影响
  source_servers.[N].id
    string    源端服务器ID
  source_servers.[N].ip
    string    源端服务器的IP地址
  source_servers.[N].name
    string    源端服务器名称
  source_servers.[N].enterprise_project_id
    string    企业项目ID
  source_servers.[N].add_date
    integer    源端服务器的注册时间
  source_servers.[N].os_type
    string    操作系统类型，OS_TYPE (WINDOWS/LINUX)
  source_servers.[N].os_version
    string    系统详细版本号，如CENTOS7.6等
  source_servers.[N].oem_system
    boolean    是否是OEM操作系统(Windows)
  source_servers.[N].state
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
  source_servers.[N].connected
    boolean    源端服务器与主机迁移服务端是否连接
  source_servers.[N].cpu_quantity
    integer    源端CPU核心数
  source_servers.[N].memory
    integer    源端物理内存大小（单位：字节）
  source_servers.[N].current_task.id
    string    任务ID
  source_servers.[N].current_task.name
    string    任务名称
  source_servers.[N].current_task.type
    string    迁移项目类型
    MIGRATE_BLOCK:块级迁移
    MIGRATE_FILE:文件级迁移
  source_servers.[N].current_task.state
    string    任务状态
  source_servers.[N].current_task.estimate_complete_time
    integer    预估结束时间
  source_servers.[N].current_task.start_date
    integer    开始时间
  source_servers.[N].current_task.speed_limit
    integer    限速
  source_servers.[N].current_task.migrate_speed
    number    迁移速率
  source_servers.[N].current_task.compress_rate
    number    压缩率
  source_servers.[N].current_task.start_target_server
    boolean    是否启动虚拟机
  source_servers.[N].current_task.vm_template_id
    string    虚拟机模板ID
  source_servers.[N].current_task.region_id
    string    region_id
  source_servers.[N].current_task.project_name
    string    项目名称
  source_servers.[N].current_task.project_id
    string    项目ID
  source_servers.[N].current_task.target_server.vm_id
    string    目的端服务器ID
  source_servers.[N].current_task.target_server.name
    string    目的端服务器名称
  source_servers.[N].current_task.log_collect_status
    string    日志收集状态
    INIT:就绪
    UPLOADING:上传中
    UPLOAD_FAIL:上传失败
    UPLOADED:已上传
  source_servers.[N].current_task.exist_server
    boolean    是否使用已有虚拟机
  source_servers.[N].current_task.use_public_ip
    boolean    是否使用公网IP
  source_servers.[N].current_task.clone_server.vm_id
    string    克隆服务器ID
  source_servers.[N].current_task.clone_server.name
    string    克隆虚拟机的名称
  source_servers.[N].current_task.clone_server.clone_error
    string    克隆错误信息
  source_servers.[N].current_task.clone_server.clone_state
    string    克隆状态
    NOT_READY: 未准备好
    READY: 就绪
    PREPARING: 准备创建中
    CREATING: 创建中
    ERROR: 克隆错误
    FINISHED: 克隆结束
  source_servers.[N].current_task.clone_server.error_msg
    string    克隆错误信息描述
  source_servers.[N].current_task.remain_seconds
    integer    迁移剩余时间（秒）
  source_servers.[N].current_task.log_bucket
    string    上传日志指定桶名称
  source_servers.[N].current_task.log_expire
    integer    分享链接有效期
  source_servers.[N].current_task.log_upload_time
    integer    日志上传时间
  source_servers.[N].current_task.log_share_url
    string    分享链接url
  source_servers.[N].current_task.subtask_info
    string    当前子任务及进度
  source_servers.[N].checks.[N].id
    integer    该检查项的ID
  source_servers.[N].checks.[N].params.[N]
    array<string>    参数
  source_servers.[N].checks.[N].name
    string    检查项名称
  source_servers.[N].checks.[N].result
    string    检查结果
    OK：检查通过
    WARN：警告
    ERROR:检查不通过
  source_servers.[N].checks.[N].error_code
    string    检查不通过的错误码
  source_servers.[N].checks.[N].error_or_warn
    string    检查的错误或者警告
  source_servers.[N].checks.[N].error_params
    string    检查不通过的错误参数
  source_servers.[N].init_target_server.disks.[N].name
    string    磁盘名称
  source_servers.[N].init_target_server.disks.[N].size
    integer    磁盘大小，单位：字节
  source_servers.[N].init_target_server.disks.[N].device_use
    string    磁盘的作用
    BOOT：BOOT设备
    OS：系统设备
    NORMAL:平常
  source_servers.[N].init_target_server.disks.[N].used_size
    integer    磁盘已使用大小，以字节为单位
  source_servers.[N].init_target_server.disks.[N].physical_volumes.[N].device_use
    string    分区类型，普通分区，启动分区，系统分区
  source_servers.[N].init_target_server.disks.[N].physical_volumes.[N].file_system
    string    文件系统类型
  source_servers.[N].init_target_server.disks.[N].physical_volumes.[N].index
    integer    顺序
  source_servers.[N].init_target_server.disks.[N].physical_volumes.[N].mount_point
    string    挂载点
  source_servers.[N].init_target_server.disks.[N].physical_volumes.[N].name
    string    名称，windows表示盘符，Linux表示设备号
  source_servers.[N].init_target_server.disks.[N].physical_volumes.[N].size
    integer    大小
  source_servers.[N].init_target_server.disks.[N].physical_volumes.[N].inode_size
    integer    inode数量
  source_servers.[N].init_target_server.disks.[N].physical_volumes.[N].used_size
    integer    使用大小
  source_servers.[N].init_target_server.disks.[N].physical_volumes.[N].uuid
    string    GUID，可从源端查询
  source_servers.[N].init_target_server.volume_groups.[N].components
    string    Pv信息
  source_servers.[N].init_target_server.volume_groups.[N].free_size
    integer    剩余空间
  source_servers.[N].init_target_server.volume_groups.[N].logical_volumes.[N].block_count
    integer    块数量
  source_servers.[N].init_target_server.volume_groups.[N].logical_volumes.[N].block_size
    integer    块大小
  source_servers.[N].init_target_server.volume_groups.[N].logical_volumes.[N].file_system
    string    文件系统
  source_servers.[N].init_target_server.volume_groups.[N].logical_volumes.[N].inode_size
    integer    inode数量
  source_servers.[N].init_target_server.volume_groups.[N].logical_volumes.[N].inode_nums
    integer    inode节点数量
  source_servers.[N].init_target_server.volume_groups.[N].logical_volumes.[N].device_use
    string    分区类型
    无强约束，可为空值，常见取值如下
    NORMAL：平常
    OS：系统设备
    BOOT：BOOT设备
    VOLUME_GROUP：VolumeGroup组成设备
    BTRFS：BTRFS组成设备
  source_servers.[N].init_target_server.volume_groups.[N].logical_volumes.[N].mount_point
    string    挂载点
  source_servers.[N].init_target_server.volume_groups.[N].logical_volumes.[N].name
    string    名称
  source_servers.[N].init_target_server.volume_groups.[N].logical_volumes.[N].size
    integer    大小
  source_servers.[N].init_target_server.volume_groups.[N].logical_volumes.[N].used_size
    integer    使用大小
  source_servers.[N].init_target_server.volume_groups.[N].logical_volumes.[N].free_size
    integer    剩余空间
  source_servers.[N].init_target_server.volume_groups.[N].name
    string    名称
  source_servers.[N].init_target_server.volume_groups.[N].size
    integer    大小
  source_servers.[N].replicatesize
    integer    已复制的大小（单位：字节）
  source_servers.[N].stage_action_time
    integer    迁移周期（migration_cycle）上一次变化的时间
  source_servers.[N].totalsize
    integer    需要迁移的数据量总大小（单位：字节）
  source_servers.[N].last_visit_time
    integer    Agent上一次连接状态发生变化的时间
  source_servers.[N].migration_cycle
    string    迁移周期
    cutovering:启动目的端中
    cutovered:启动目的端完成
    checking:检查中
    setting:设置中
    replicating:复制中
    syncing:同步中
  source_servers.[N].state_action_time
    integer    源端状态（state）上次发生变化的时间
  source_servers.[N].is_consistency_result_exist
    boolean    是否有一致性校验结果
  source_servers.[N].has_tc
    boolean    是否安装tc组件，Linux系统此参数为必选
  source_servers.[N].start_type
    string    启动方式
    可以取值MANUAL、AUTO或者空，不进行校验。
    默认值取值MANUAL，其余则表示从MGC平台启动
```

## 输出示例

### 成功响应示例（HTTP 200）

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
      "enterprise_project_id": "0",
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "init_target_server": {
        "disks": [
          {
            "device_use": "OS",
            "name": "Disk 0",
            "size": 42949672960
          }
        ],
        "volume_groups": []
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
        ],
        "volume_groups": []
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
      "has_tc": true,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "init_target_server": {
        "disks": [
          {
            "device_use": "BOOT",
            "name": "/dev/vda",
            "size": 42949672960
          }
        ],
        "volume_groups": []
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
      "has_tc": true,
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
        ],
        "volume_groups": []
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
        ],
        "volume_groups": []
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
      "has_tc": true,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "init_target_server": {
        "disks": [
          {
            "device_use": "BOOT",
            "name": "sda",
            "size": 85899345920
          },
          {
            "device_use": "NORMAL",
            "name": "sdb",
            "size": 214748364800
          }
        ],
        "volume_groups": []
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
      "has_tc": true,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "init_target_server": {
        "disks": [
          {
            "device_use": "BOOT",
            "name": "sda",
            "size": 85899345920
          },
          {
            "device_use": "NORMAL",
            "name": "sdb",
            "size": 214748364800
          }
        ],
        "volume_groups": []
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
      "has_tc": true,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "init_target_server": {
        "disks": [
          {
            "device_use": "BOOT",
            "name": "sda",
            "size": 85899345920
          },
          {
            "device_use": "NORMAL",
            "name": "sdb",
            "size": 214748364800
          }
        ],
        "volume_groups": []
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
      "has_tc": true,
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
        ],
        "volume_groups": []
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
      "has_tc": true,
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
        ],
        "volume_groups": []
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
