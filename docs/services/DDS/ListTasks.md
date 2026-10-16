# ListTasks

根据指定条件查询任务中心中的任务列表和详情。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3.1/{{project_id}}/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    required    string    query    查询结束时间，格式为“yyyy-mm-ddThh:mm:ssZ”，且大于查询开始时间，时间跨度不超过30天。
    其中，T指某个时间的开始，Z指时区偏移量。
  --start_time
    required    string    query    查询开始时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始，Z指时区偏移量
  --id
    optional    string    query    任务ID。
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100。
  --name
    optional    string    query    任务名称。对应取值如下：
    - "CreateMongoDB"：创建集群实例
    - "CreateMongoDBReplica"：创建副本集实例
    - "CreateMongoDBReplicaSingle"：创建单节点实例
    - "EnlargeMongoDBVolume"：磁盘扩容
    - "ResizeMongoDBInstance"：社区版实例规格变更
    - "ResizeDfvMongoDBInstance"：社区增强版实例规格变更
    - "EnlargeMongoDBGroup"：添加节点
    - "ReplicaSetEnlargeNode"：副本集添加备节点
    - "AddReadonlyNode"：添加只读节点
    - "RestartInstance"：重启集群实例
    - "RestartGroup"：重启集群节点组
    - "RestartNode"：重启集群节点
    - "RestartReplicaSetInstance"：重启副本集实例
    - "RestartReplicaSingleInstance"：重启单节点实例
    - "SwitchPrimary"：主备切换
    - "ModifyIp"：修改内网地址
    - "ModifySecurityGroup"：修改安全组
    - "ModifyPort"：修改数据库端口
    - "BindPublicIP"：绑定弹性IP
    - "UnbindPublicIP"：解绑弹性IP
    - "SwitchInstanceSSL"：切换SSL
    - "AzMigrate"：迁移可用区
    - "CreateIp"：显示shard/config IP
    - "ModifyOpLogSize"：修改oplog大小
    - "RestoreMongoDB"：集群恢复到新实例
    - "RestoreMongoDB_Replica"：副本集恢复到新实例
    - "RestoreMongoDB_Replica_Single"：单节点恢复到新实例
    - "RestoreMongoDB_Replica_PITR"：副本集恢复到指定时间点
    - "MongodbSnapshotBackup"：创建物理备份
    - "MongodbSnapshotEBackup"：创建快照备份
    - "MongodbRestoreData2CurrentInstance"：备份恢复到当前实例
    - "MongodbRestoreData2NewInstance"：备份恢复到新实例
    - "MongodbPitr2CurrentInstance"：备份恢复到当前实例指定时间点
    - "MongodbPitr2NewInstance"：备份恢复到新实例指定时间点
    - "MongodbRecycleBackup"：备份回收
    - "MongodbRestoreTable"：库表级时间点恢复
    - "UpgradeDatabaseVersion"：升级数据库补丁
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
  --status
    optional    string    query    任务状态： 取值为“Running”为执行中； 取值为“Completed”为完成； 取值为“Failed” 为失败。
```

## 请求示例

1. 执行 `hcloud DDS ListTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS ListTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "start_time": "value",
    "status": "value"
  }
}
```

```bash
hcloud DDS ListTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobs.[N].id
    string    任务ID。
  jobs.[N].name
    string    任务名称。
  jobs.[N].instance_id
    string    实例ID。
  jobs.[N].instance_name
    string    实例名称。
  jobs.[N].status
    string    任务状态。取值为“Running”为执行中； 取值为“Completed”为完成； 取值为“Failed” 为失败。
  jobs.[N].progress
    string    任务执行进度。
    说明
    执行中状态才返回执行进度，例如“60%”，表示任务执行进度为60%，否则返回“”。 任务执行进度。
  jobs.[N].fail_reason
    string    任务执行失败时的错误信息。
  jobs.[N].created_at
    string    创建时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  jobs.[N].ended_at
    string    结束时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  total_count
    integer    任务列表总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n“total_count”：1，\n  \"jobs\": [\n    {\n      \"id\": \"2f406db7-bdc4-402f-9dc4-2c1b094a5f93\",\n      \"name\": \"RestartReplicaSetInstance\",\n      \"status\": \"Completed\",\n      \"created_at\": \"2022-09-05T06:24:14+0000\",\n      \"ended_at\": \"2022-09-05T06:25:43+0000\",\n      \"progress\": \"\",\n      \"instance_id\": \"1f311e6a299345d7bbc878874844e233in02\",\n      \"instance_name\": \"dds-6be2-fwyrestore\",\n      \"fail_reason\": \"\"\n    }\n  ]\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
