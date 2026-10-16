# UpdateTaskSpeed

此接口由安装在源端服务器上的迁移Agent在数据迁移阶段调用，用来将迁移的具体进度上报给SMS服务端。
迁移Agent自动调用此接口用于上报数据迁移进度，您无需调用此接口。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`PUT /v3/tasks/{{task_id}}/progress`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    主机迁移任务的ID
  --process_trace
    required    string    body    迁移或同步时，具体的迁移详情
  --progress
    required    integer    body    当前上报的子任务的最新百分比进度
  --replicatesize
    required    integer    body    当前任务已经复制的数据量大小（B）
  --subtask_name
    required    string    body    当前上报进度的子任务名称，子任务名称包括：
    创建虚拟机 CREATE_CLOUD_SERVER
    配置安全通道 SSL_CONFIG
    挂载代理镜像 ATTACH_AGENT_IMAGE
    卸载代理镜像 DETTACH_AGENT_IMAGE
    Linux分区格式化 FORMAT_DISK_LINUX
    Linux分区格式化(文件级） FORMAT_DISK_LINUX_FILE
    Linux分区格式化(块级） FORMAT_DISK_LINUX_BLOCK
    Windows分区格式化 FORMAT_DISK_WINDOWS
    Linux文件级数据迁移 MIGRATE_LINUX_FILE,
    Linux块级数据迁移 MIGRATE_LINUX_BLOCK
    Windows块级数据迁移 MIGRATE_WINDOWS_BLOCK
    克隆一个虚拟机 CLONE_VM
    Linux文件级数据同步 SYNC_LINUX_FILE
    Linux块级数据同步 SYNC_LINUX_BLOCK
    Windows块级数据同步 SYNC_WINDOWS_BLOCK
    Linux配置修改 CONFIGURE_LINUX
    Linux配置修改(块级）CONFIGURE_LINUX_BLOCK
    Linux配置修改（文件级） CONFIGURE_LINUX_FILE
    Windows配置修改 CONFIGURE_WINDOWS
  --totalsize
    required    integer    body    当前任务的总迁移数据大小
  --agent_cpu_usage
    optional    number    body    Agent的CPU使用率，0到100，单位是百分比
  --agent_disk_io
    optional    number    body    Agent的磁盘I/O值，单位是Mbit/s
  --agent_mem_usage
    optional    number    body    Agent的内存使用值，单位是MB
  --agent_time
    optional    string    body    Agent的当前时间，用于超速检测，因为限速值是可以分时间段设置的
  --compress_rate
    optional    number    body    实施文件压缩率
  --migrate_speed
    optional    number    body    实施迁移速率，单位Mbit/s
  --need_migration_test
    optional    boolean    body    是否开启迁移演练
  --remain_time
    optional    integer    body    剩余时间
  --total_cpu_usage
    optional    number    body    主机的CPU使用率，0到100，单位是百分比
  --total_disk_io
    optional    number    body    主机的磁盘I/O值，单位是Mbit/s
  --total_mem_usage
    optional    number    body    主机的内存使用值，单位是MB
```

## 请求示例

1. 执行 `hcloud SMS UpdateTaskSpeed --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMS UpdateTaskSpeed --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agent_cpu_usage": 1,
    "agent_disk_io": 1,
    "agent_mem_usage": 1,
    "agent_time": "value",
    "compress_rate": 1,
    "migrate_speed": 1,
    "need_migration_test": true,
    "process_trace": "value",
    "progress": 1,
    "remain_time": 1,
    "replicatesize": 1,
    "subtask_name": "value",
    "total_cpu_usage": 1,
    "total_disk_io": 1,
    "total_mem_usage": 1,
    "totalsize": 1
  },
  "path": {
    "task_id": "value"
  }
}
```

```bash
hcloud SMS UpdateTaskSpeed --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    上报数据迁移进度和速率成功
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
