# ListTasks

在设置目的端后，主机迁移服务会自动创建迁移任务，使用该接口可以查询迁移任务列表。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`GET /v3/tasks`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --enterprise_project_id
    optional    string    query    需要查询的企业项目ID
  --id
    optional    string    query    任务的ID
  --limit
    optional    integer    query    每一页记录的任务数量
  --name
    optional    string    query    任务的名称
  --offset
    optional    integer    query    偏移量
  --source_server_id
    optional    string    query    源端服务器的ID
  --state
    optional    string    query    迁移任务状态
    READY:准备就绪
    RUNNING:迁移中
    SYNCING:同步中
    MIGRATE_SUCCESS:迁移成功
    MIGRATE_FAIL:迁移失败
    ABORTING:中止中
    ABORT:中止
    DELETING::删除中
    SYNC_F_ROLLBACKING:同步失败回滚中
    SYNC_F_ROLLBACK_SUCCESS:同步失败回滚成功
```

## 请求示例

1. 执行 `hcloud SMS ListTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMS ListTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "enterprise_project_id": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "source_server_id": "value",
    "state": "value"
  }
}
```

```bash
hcloud SMS ListTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    符合要求的任务数量，不受分页影响
  tasks.[N].id
    string    迁移任务ID
  tasks.[N].name
    string    任务名称（用户自定义）
  tasks.[N].type
    string    任务类型，创建时必选，更新时可选
    MIGRATE_FILE:文件级迁移
    MIGRATE_BLOCK:块级迁移
  tasks.[N].os_type
    string    操作系统类型，分为WINDOWS和LINUX，创建时必选，更新时可选
  tasks.[N].state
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
  tasks.[N].estimate_complete_time
    integer    预估完成时间
  tasks.[N].create_date
    integer    任务创建时间
  tasks.[N].priority
    integer    进程优先级
    0：低
    1：标准
    2：高
  tasks.[N].speed_limit
    integer    迁移限速
  tasks.[N].migrate_speed
    number    迁移速率，单位：Mbit/s
  tasks.[N].compress_rate
    number    压缩率
  tasks.[N].start_target_server
    boolean    迁移完成后是否启动目的端服务器
    true：启动
    false：停止
  tasks.[N].error_json
    string    错误信息
  tasks.[N].total_time
    integer    任务总耗时
  tasks.[N].migration_ip
    string    目的端服务器的IP地址。
    公网迁移时请填写弹性IP地址
    专线迁移时请填写私有IP地址
  tasks.[N].sub_tasks.[N].id
    integer    子任务ID
  tasks.[N].sub_tasks.[N].name
    string    子任务名称
  tasks.[N].sub_tasks.[N].progress
    integer    子任务的进度，取值为0-100之间的整数
  tasks.[N].sub_tasks.[N].start_date
    integer    子任务开始时间
  tasks.[N].sub_tasks.[N].end_date
    integer    子任务结束时间（如果子任务还没有结束，则为空）
  tasks.[N].sub_tasks.[N].process_trace
    string    迁移或同步时，具体的迁移详情
  tasks.[N].source_server.id
    string    源端在SMS数据库中的ID
  tasks.[N].source_server.ip
    string    源端服务器ip，注册源端时必选，更新非必选
  tasks.[N].source_server.name
    string    用来区分不同源端服务器的名称
  tasks.[N].source_server.os_type
    string    源端服务器的OS类型，分为Windows和Linux，注册必选，更新非必选
  tasks.[N].source_server.os_version
    string    操作系统版本，注册必选，更新非必选
  tasks.[N].source_server.oem_system
    boolean    是否是OEM操作系统(Windows)
  tasks.[N].source_server.state
    string    当前源端服务器状态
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
  tasks.[N].enterprise_project_id
    string    迁移项目ID
  tasks.[N].target_server.id
    string    目的端在SMS数据库中的ID
  tasks.[N].target_server.vm_id
    string    目的端虚机ID
  tasks.[N].target_server.name
    string    目的端服务器名称
  tasks.[N].target_server.ip
    string    目的端服务器IP
  tasks.[N].target_server.os_type
    string    目的端服务器的OS类型
    WINDOWS:WINDOWS系统
    LINUX:LINUX系统
  tasks.[N].target_server.os_version
    string    操作系统版本
  tasks.[N].log_collect_status
    string    日志收集状态
    INIT:就绪
    UPLOADING:上传中
    UPLOAD_FAIL:上传失败
    UPLOADED:已上传
  tasks.[N].clone_server.vm_id
    string    克隆服务器ID
  tasks.[N].clone_server.name
    string    克隆虚拟机的名称
  tasks.[N].syncing
    boolean    是否同步
  tasks.[N].network_check_info.domain_connectivity
    boolean    域名连通性
  tasks.[N].network_check_info.destination_connectivity
    boolean    目的端连通性
  tasks.[N].network_check_info.network_delay
    number    网络时延（ms）
  tasks.[N].network_check_info.network_jitter
    number    网络抖动（ms）
  tasks.[N].network_check_info.migration_speed
    number    带宽速率（Mbit/s）
  tasks.[N].network_check_info.loss_percentage
    number    丢包率（%）
  tasks.[N].network_check_info.cpu_usage
    number    CPU占用率（%）
  tasks.[N].network_check_info.mem_usage
    number    内存占用率（%）
  tasks.[N].network_check_info.evaluation_result
    string    评估结果
  tasks.[N].special_config.[N].config_key
    string    配置类型
    MIGRATE_EXCLUDE_DIR: 迁移时设定的不迁移目录
    SYNC_EXCLUDE_DIR: 同步时设定的不同步目录
    ONLY_SYNC_DIR: 同步时设定的同步目录
    CONSISTENCY_DIR: 一致性校验的目录
    CONSISTENCY_DIR_ILLEGAL: 一致性校验后非法目录
    LINUX_BLOCK_COMPRESS_THREAD_NUM: linux块迁移压缩线程个数
    MIGRATE_DST_IP: 迁移目的ip
    LINUX_BLOCK_CACHE_SIZE: linux块迁移缓存大小
    LINUX_CPU_LIMIT: linux的cpu限制
    LINUX_MEM_LIMIT: linux的内存限制
    LINUX_IO_LIMIT: linux的IO限制
    NUM_PROCESS_MIGRATE: 迁移进程数
    NUM_PROCESS_SYNC: 同步进程数
    CONSISTENCY_RECHECK: 一致性校验再检
    CONSISTENCY_MODE: 一致性校验模式
    DYNAMIC_PORT: 动态端口
    INSTALL_PWD_AGENT: 是否安装密码重置插件，取值"true"表示安装，默认为"true"
  tasks.[N].special_config.[N].config_value
    string    具体配置参数字段，保存于数据库，最终在agent端进行解析
  tasks.[N].special_config.[N].config_status
    string    描述配置状态的保留字段
  tasks.[N].total_cpu_usage
    number    主机的CPU使用率，单位是百分比
  tasks.[N].agent_cpu_usage
    number    Agent的CPU使用率，单位是百分比
  tasks.[N].total_mem_usage
    number    主机的内存使用值，单位是MB
  tasks.[N].agent_mem_usage
    number    Agent的内存使用值，单位是MB
  tasks.[N].total_disk_io
    number    主机的磁盘I/O值，单位是Mbit/s
  tasks.[N].agent_disk_io
    number    Agent的磁盘I/O值，单位是Mbit/s
  tasks.[N].need_migration_test
    boolean    是否开启迁移演练
  tasks.[N].subtask_info
    string    当前子任务及进度
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 3,
  "tasks": [
    {
      "create_date": 1585139506000,
      "error_json": "",
      "estimate_complete_time": null,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "log_collect_status": "INIT",
      "migrate_speed": 0,
      "migration_ip": "",
      "name": "sms_task_lxxxx11",
      "os_type": "LINUX",
      "priority": 1,
      "source_server": {
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "ip": "192.168.*.107",
        "name": "xxx-linux-1",
        "oem_system": false,
        "os_type": "LINUX",
        "os_version": "CENTOS_7_6_64BIT",
        "state": "AVAILABLE"
      },
      "speed_limit": 0,
      "start_target_server": true,
      "state": "MIGRATE_SUCCESS",
      "target_server": {
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "ip": null,
        "name": "",
        "os_type": "LINUX",
        "os_version": null,
        "vm_id": ""
      },
      "total_time": 3878000,
      "type": "MIGRATE_FILE"
    },
    {
      "create_date": 1585138569000,
      "error_json": "",
      "estimate_complete_time": null,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "log_collect_status": "INIT",
      "migrate_speed": 0,
      "migration_ip": "",
      "name": "sms_task_xxx22",
      "os_type": "WINDOWS",
      "priority": 1,
      "source_server": {
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "ip": "192.168.*.245",
        "name": "xxx-windows-2",
        "oem_system": false,
        "os_type": "WINDOWS",
        "os_version": "WINDOWS2012_R2_64BIT",
        "state": "AVAILABLE"
      },
      "speed_limit": 0,
      "start_target_server": true,
      "state": "MIGRATE_SUCCESS",
      "target_server": {
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "ip": null,
        "name": "",
        "os_type": "WINDOWS",
        "os_version": "WINDOWS2012_R2_64BIT",
        "vm_id": ""
      },
      "total_time": 10824000,
      "type": "MIGRATE_BLOCK"
    },
    {
      "create_date": 1566130392000,
      "error_json": "",
      "estimate_complete_time": null,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "log_collect_status": "INIT",
      "migrate_speed": 0,
      "migration_ip": "192.168.1.201",
      "name": "sms_task_leddesktop",
      "os_type": "WINDOWS",
      "priority": 1,
      "source_server": null,
      "speed_limit": 200,
      "start_target_server": true,
      "state": "MIGRATE_SUCCESS",
      "target_server": {
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "ip": null,
        "name": "xxx-sms-target",
        "os_type": "WINDOWS",
        "os_version": "WINDOWS2008_R2_64BIT",
        "vm_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001"
      },
      "total_time": 882000,
      "type": "MIGRATE_BLOCK"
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
