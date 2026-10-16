# ShowDisasterDetail

该接口用于查询单个容灾详情。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/disaster-recovery/{{disaster_recovery_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --disaster_recovery_id
    required    string    path    **参数解释**：
    容灾ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DWS ShowDisasterDetail --cli-profile=profileName --project_id=value --disaster_recovery_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  disaster_recovery.id
    string    **参数解释**：
    容灾ID。
    **取值范围**：
    不涉及。
  disaster_recovery.name
    string    **参数解释**：
    容灾名称。
    **取值范围**：
    不涉及。
  disaster_recovery.dr_type
    string    **参数解释**：
    容灾类型。
    **取值范围**：
    - az，跨az容灾。
    - region，跨region容灾。
  disaster_recovery.status
    string    **参数解释**：
    容灾状态。
    **取值范围**：
    - creating，容灾创建中。
    - create_failed，容灾创建失败。
    - unstart，容灾未启动。
    - starting，容灾启动中。
    - start_failed，容灾启动失败。
    - running，容灾运行中。
    - stopping，容灾停止中。
    - stop_failed，容灾停止失败。
    - switchovering，灾备切换中。
    - abnormal，容灾异常。
    - deleting，容灾删除中。
    - deleted，容灾已删除。
  disaster_recovery.primary_cluster.id
    string    **参数解释**：
    容灾集群信息ID。
    **取值范围**：
    不涉及。
  disaster_recovery.primary_cluster.name
    string    **参数解释**：
    容灾集群名称。
    **取值范围**：
    不涉及。
  disaster_recovery.primary_cluster.cluster_az
    string    **参数解释**：
    容灾集群所在可用区。
    **取值范围**：
    不涉及。
  disaster_recovery.primary_cluster.role
    string    **参数解释**：
    容灾集群角色。
    **取值范围**：
    不涉及。
  disaster_recovery.primary_cluster.region
    string    **参数解释**：
    容灾集群所在region。
    **取值范围**：
    不涉及。
  disaster_recovery.primary_cluster.status
    string    **参数解释**：
    容灾集群状态。
    **取值范围**：
    - backuping，备份运行中。
    - restoring，恢复运行中。
    - stopped，集群已停止。
    - waiting，容灾运行中。
    - abnormal，容灾异常。
    - drDeleted，容灾已删除。
  disaster_recovery.primary_cluster.progress
    string    **参数解释**：
    容灾进度。
    **取值范围**：
    不涉及。
  disaster_recovery.primary_cluster.last_success_time
    string    **参数解释**：
    上一次容灾时间。
    **取值范围**：
    不涉及。
  disaster_recovery.primary_cluster.obs_bucket_name
    string    **参数解释**：
    OBS桶名称。
    **取值范围**：
    不涉及。
  disaster_recovery.primary_cluster.datastore_version
    string    **参数解释**：
    数据库版本。
    **取值范围**：
    不涉及。
  disaster_recovery.primary_cluster.datastore_type
    string    **参数解释**：
    数据库类型。
    **取值范围**：
    不涉及。
  disaster_recovery.primary_cluster.disk_capacity
    string    **参数解释**：
    磁盘容量。
    **取值范围**：
    不涉及。
  disaster_recovery.primary_cluster.disk_used
    string    **参数解释**：
    磁盘使用率。
    **取值范围**：
    不涉及。
  disaster_recovery.standby_cluster.id
    string    **参数解释**：
    容灾集群信息ID。
    **取值范围**：
    不涉及。
  disaster_recovery.standby_cluster.name
    string    **参数解释**：
    容灾集群名称。
    **取值范围**：
    不涉及。
  disaster_recovery.standby_cluster.cluster_az
    string    **参数解释**：
    容灾集群所在可用区。
    **取值范围**：
    不涉及。
  disaster_recovery.standby_cluster.role
    string    **参数解释**：
    容灾集群角色。
    **取值范围**：
    不涉及。
  disaster_recovery.standby_cluster.region
    string    **参数解释**：
    容灾集群所在region。
    **取值范围**：
    不涉及。
  disaster_recovery.standby_cluster.status
    string    **参数解释**：
    容灾集群状态。
    **取值范围**：
    - backuping，备份运行中。
    - restoring，恢复运行中。
    - stopped，集群已停止。
    - waiting，容灾运行中。
    - abnormal，容灾异常。
    - drDeleted，容灾已删除。
  disaster_recovery.standby_cluster.progress
    string    **参数解释**：
    容灾进度。
    **取值范围**：
    不涉及。
  disaster_recovery.standby_cluster.last_success_time
    string    **参数解释**：
    上一次容灾时间。
    **取值范围**：
    不涉及。
  disaster_recovery.standby_cluster.obs_bucket_name
    string    **参数解释**：
    OBS桶名称。
    **取值范围**：
    不涉及。
  disaster_recovery.standby_cluster.datastore_version
    string    **参数解释**：
    数据库版本。
    **取值范围**：
    不涉及。
  disaster_recovery.standby_cluster.datastore_type
    string    **参数解释**：
    数据库类型。
    **取值范围**：
    不涉及。
  disaster_recovery.standby_cluster.disk_capacity
    string    **参数解释**：
    磁盘容量。
    **取值范围**：
    不涉及。
  disaster_recovery.standby_cluster.disk_used
    string    **参数解释**：
    磁盘使用率。
    **取值范围**：
    不涉及。
  disaster_recovery.dr_sync_period
    string    **参数解释**：
    容灾同步周期。
    **取值范围**：
    不涉及。
  disaster_recovery.start_time
    string    **参数解释**：
    容灾启动时间。
    **取值范围**：
    不涉及。
  disaster_recovery.create_time
    string    **参数解释**：
    容灾创建时间。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "disaster_recovery": {
    "create_time": "2023-04-28T08:51:54",
    "dr_sync_period": "3H",
    "dr_type": "region",
    "id": "b303b78d-438c-41dd-aaf6-c98eea1fc2a6",
    "name": "dws-it-02",
    "primary_cluster": {
      "cluster_az": "cn-north-7c",
      "datastore_type": "dws",
      "datastore_version": "9.1.0.222",
      "disk_capacity": "300.00",
      "disk_used": "5.07",
      "id": "3de21046-e65e-4fcf-86bf-583115b39c27",
      "last_success_time": "2023-04-29T06:39:56",
      "name": "dws-203-primary",
      "obs_bucket_name": null,
      "progress": "100",
      "region": "cn-north-7",
      "role": "primary",
      "status": "waiting"
    },
    "standby_cluster": {
      "cluster_az": null,
      "datastore_type": "dws",
      "datastore_version": "9.1.0.222",
      "disk_capacity": "300.00",
      "disk_used": "5.07",
      "id": "5d946c51-9ffa-49e3-9129-2bea4d23d3fd",
      "last_success_time": "2023-04-29T06:39:56",
      "name": "dws-205-standby",
      "obs_bucket_name": null,
      "progress": "100",
      "region": "cn-north-208",
      "role": "standby",
      "status": "waiting"
    },
    "start_time": "2023-04-28T09:23:38",
    "status": "running"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
