# ExportJobList

导出任务列表

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/export-jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_type
    required    string    body    DRS任务的业务场景类型。用于筛选导出特定业务场景类型的任务列表。
    取值：
    - migration 实时迁移
    - sync 实时同步
    - backupMigration 备份迁移
    - subscription 订阅
    - cloudDataGuard 实时灾备
  --billing_mode
    optional    string    body    计费模式。当job_type取值：migration,sync,cloudDataGuard，支持该参数填写。取值："1"表示包年包月，"0"表示按需计费
  --billing_tag
    optional    string    body    计费标识。当job_type取值：migration,sync,cloudDataGuard,subscription，该参数支持填写。取值"0"表示计费中，"1"表示未计费
  --completed_at
    optional    string    body    完成时间。在job_type是backupMigration时支持该参数填写， 表示任务完成时间，比如"2026-05-25T13:41:00.127Z|2026-05-28T13:41:00.999Z"
  --create_at
    optional    string    body    创建时间。
    当job_type取值：migration,sync,cloudDataGuard， 任务创建时间，比如"2026-05-25T13:41:00.127Z|2026-05-28T13:41:00.999Z"
    当job_type取值：backupMigration， 表示任务创建时间，比如"2026-05-25T13:41:00.127Z|2026-05-28T13:41:00.999Z"
    当job_type取值：subscription，表示消费时间点，比如"2026-05-25T13:25:46.383Z|2026-05-28T13:25:46.999Z"
  --dbs_instance_ids.[N]
    optional    array<string>    body    数据库实例ID，最大数量为10。
  --description
    optional    string    body    描述。
  --direction
    optional    string    body    数据流动方向。
    当job_type取值migration,sync时支持传值。
    取值：
    - up：入云
    - down：出云
    - non-dbs：自建
    - multiWrite：双向同步。
    当job_type取值cloudDataGuard时支持传值，
    取值：
    - up：本云为备
    - down：本云为主
    - multiWrite：双主灾备
  --engine_type
    optional    string    body    引擎类型。当job_type取值：migration,sync,cloudDataGuard，该参数支持填写。当job_type取值：backupMigration 时，该参数默认值是sqlserver
  --enterprise_project_id
    optional    string    body    企业项目ID。
  --inner_ip
    optional    string    body    DRS绑定的内网IP。当job_type取值：migration,sync,cloudDataGuard，支持该参数填写。
  --instance_ip
    optional    string    body    DRS绑定的数据库实例IP。当job_type取值：migration,sync,cloudDataGuard，支持该参数填写。
  --name
    optional    string    body    任务名称。
  --net_type
    optional    string    body    网络类型。取值：
    eip：公网网络。
    vpc：VPC网络。
    vpn：VPN、专线网络。
    当job_type取值：migration,sync,cloudDataGuard，该参数支持填写。
  --public_ip
    optional    string    body    实例绑定的公网IP。当job_type取值：migration,sync,cloudDataGuard，支持该参数填写。
  --sort_dir
    optional    string    body    降序或升序（分别对应desc和asc，默认为“desc”）。
  --sort_key
    optional    string    body    返回结果按该关键字排序，默认为“create_time”。
    当前支持排序的关键字：
    name
    status
    create_time
    net_type
    job_direction
    pay_mode
  --spec_type
    optional    string    body    规格类型。当job_type取值：migration,sync,cloudDataGuard，支持该参数填写。
    取值如下：
    2xlarge：极大规格。
    xlarge：超大规格。
    high：大规格。
    medium：中规格。
    small：小规格。
    micro：极小规格。
  --status
    optional    string    body    任务状态。默认查询所有状态的任务
    - 当job_type取值：migration,sync,cloudDataGuard
        对应的任务状态取值如下：
        CREATING：创建中。
        CREATE_FAILED：创建失败。
        CONFIGURATION：配置中。
        STARTJOBING：启动中。
        WAITING_FOR_START：等待启动中。
        START_JOB_FAILED：任务启动失败。
        FULL_TRANSFER_STARTED：全量迁移中，灾备场景为初始化。
        FULL_TRANSFER_FAILED：全量迁移失败，灾备场景为初始化失败。
        FULL_TRANSFER_COMPLETE：全量迁移完成，灾备场景为初始化完成。
        INCRE_TRANSFER_STARTED：增量迁移中，灾备场景为灾备中。
        INCRE_TRANSFER_FAILED：增量迁移失败，灾备场景为灾备异常。
        RELEASE_RESOURCE_STARTED：结束任务中。
        RELEASE_RESOURCE_FAILED：结束任务失败。
        RELEASE_RESOURCE_COMPLETE：已结束。
        CHANGE_JOB_STARTED：任务变更中。
        CHANGE_JOB_FAILED：任务变更失败。
        CHILD_TRANSFER_STARTING：子任务启动中。
        CHILD_TRANSFER_STARTED：子任务迁移中。
        CHILD_TRANSFER_COMPLETE：子任务迁移完成。
        CHILD_TRANSFER_FAILED：子任务迁移失败。
        RELEASE_CHILD_TRANSFER_STARTED：子任务结束中。
        RELEASE_CHILD_TRANSFER_COMPLETE：子任务已结束。其中，异常状态可单独查询，也可以通过以下方式查询全部异常任务：CREATE_FAILED，START_JOB_FAILED，FULL_TRANSFER_FAILED，INCRE_TRANSFER_FAILED，RELEASE_RESOURCE_FAILED，CHANGE_JOB_FAILED，CHILD_TRANSFER_FAILED。
    - 当job_type取值：backupMigration 
    	对应的任务状态取值如下：
        SUBSCRIPTION_STARTED：创建中。
        CREATE_FAILED：创建失败。
        SUBSCRIPTION_FAILED：订阅失败。
        CONFIGURATION：配置中。
        STARTJOBING：启动中。
        REBUILD_NODE_STARTED：故障恢复。
        REBUILD_NODE_FAILED：故障恢复失败。
        START_JOB_FAILED：任务启动失败。
    - 当job_type取值：subscription 
    	对应的任务状态取值如下：
        SUCCESS：成功。
        TRANSFERRING：备份迁移中。
        FAILED：失败。
        PRECHECK FAILED：预检查失败。
  --tag
    optional    string    body    标签
  --task_type
    optional    string    body    同步类型。当job_type取值migration,sync时支持传值。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRS ExportJobList/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ExportJobList/v5 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "billing_mode": "0",
    "billing_tag": "0",
    "completed_at": "string",
    "create_at": "string",
    "dbs_instance_ids": [
      {}
    ],
    "description": "string",
    "direction": "up",
    "engine_type": "string",
    "enterprise_project_id": "string",
    "inner_ip": "string",
    "instance_ip": "string",
    "job_type": "migration",
    "name": "string",
    "net_type": "eip",
    "public_ip": "string",
    "sort_dir": "string",
    "sort_key": "string",
    "spec_type": "2xlarge",
    "status": "CREATING",
    "tag": " {11: \"12\"}",
    "task_type": "FULL_INCR_TRANS"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRS ExportJobList/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  id
    string    异步任务ID。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "id": "0eacda0b-9422-4535-8b62-537d1833638b"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000023",
  "error_msg": "program exception"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
