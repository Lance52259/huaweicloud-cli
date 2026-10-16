# ListSnapshotDetails

该接口用于使用快照ID查询快照详情。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/snapshots/{{snapshot_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --snapshot_id
    required    string    path    **参数解释**：
    快照ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DWS ListSnapshotDetails --cli-profile=profileName --project_id=value --snapshot_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  snapshot.id
    string    **参数解释**：
    快照ID。
    **取值范围**：
    不涉及。
  snapshot.name
    string    **参数解释**：
    快照名称。
    **取值范围**：
    不涉及。
  snapshot.description
    string    **参数解释**：
    快照描述。
    **取值范围**：
    不涉及。
  snapshot.started
    string    **参数解释**：
    快照创建的日期时间，格式为 ISO8601: YYYY-MM-DDThh:mm:ssZ。
    **取值范围**：
    不涉及。
  snapshot.finished
    string    **参数解释**：
    快照完成的日期时间，格式为 ISO8601: YYYY-MM-DDThh:mm:ssZ。
    **取值范围**：
    不涉及。
  snapshot.size
    number    **参数解释**：
    快照大小，单位GB。
    **取值范围**：
    不涉及。
  snapshot.status
    string    **参数解释**：
    快照状态：
    **取值范围**：
    - CREATING：创建中。
    - AVAILABLE：可用。
    - UNAVAILABLE：不可用。
    - FROZEN：普通冻结。
    - POLICE_FROZEN：公安冻结。
  snapshot.type
    string    **参数解释**：
    快照创建类型。
    **取值范围**：
    - AUTO: 自动。
    - MANUAL: 手动。
  snapshot.cluster_id
    string    **参数解释**：
    快照对应的集群ID。
    **取值范围**：
    不涉及。
  snapshot.datastore.type
    string    **参数解释**：
    集群类型。
    **取值范围**：
    - dws: dws存算一体。
    - dws3.0: dws存算分离。
    - hybrid: dws实时数仓。
  snapshot.datastore.version
    string    **参数解释**：
    集群版本。
    **取值范围**：
    不涉及。
  snapshot.cluster_name
    string    **参数解释**：
    快照对应的集群名称。
    **取值范围**：
    不涉及。
  snapshot.updated
    string    **参数解释**：
    快照更新时间。
    **取值范围**：
    不涉及。
  snapshot.bak_expected_start_time
    string    **参数解释**：
    快照预计开始时间。
    **取值范围**：
    不涉及。
  snapshot.bak_keep_day
    integer    **参数解释**：
    快照保留天数。
    **取值范围**：
    不涉及。
  snapshot.bak_period
    string    **参数解释**：
    快照策略。
    **取值范围**：
    不涉及。
  snapshot.db_user
    string    **参数解释**：
    数据库用户。
    **取值范围**：
    不涉及。
  snapshot.progress
    string    **参数解释**：
    快照进度。
    **取值范围**：
    不涉及。
  snapshot.backup_key
    string    **参数解释**：
    快照的key，在其它快照中会用到。
    **取值范围**：
    不涉及。
  snapshot.prior_backup_key
    string    **参数解释**：
    增量快照，使用的前一个快照backup_key。
    **取值范围**：
    不涉及。
  snapshot.base_backup_key
    string    **参数解释**：
    对应全量快照backup_key。
    **取值范围**：
    不涉及。
  snapshot.backup_device
    string    **参数解释**：
    备份介质。
    **取值范围**：
    NBU、OBS、obs。
  snapshot.total_backup_size
    integer    **参数解释**：
    累计快照大小。
    **取值范围**：
    不涉及。
  snapshot.base_backup_name
    string    **参数解释**：
    对应全量快照名称。
    **取值范围**：
    不涉及。
  snapshot.support_inplace_restore
    boolean    **参数解释**：
    是否支持就地恢复。
    **取值范围**：
    不涉及。
  snapshot.fine_grained_backup
    boolean    **参数解释**：
    是否是细粒度备份。
    **取值范围**：
    不涉及。
  snapshot.backup_level
    string    **参数解释**：
    备份级别。
    **取值范围**：
    cluster：集群级快照；
    schema：schema级快照；
    table：表级快照；
  snapshot.fine_grained_backup_detail.database
    string    **参数解释**：
    数据库。
    **取值范围**：
    不涉及。
  snapshot.fine_grained_backup_detail.schema_list.[N]
    array<string>    **参数解释**：
    模式列表。
    **取值范围**：
    不涉及。
  snapshot.fine_grained_backup_detail.table_list.[N]
    array<string>    **参数解释**：
    表集合。
    **取值范围**：
    不涉及。
  snapshot.guest_agent_version
    string    **参数解释**：
    guestAgent版本。
    **取值范围**：
    不涉及。
  snapshot.cluster_status
    string    **参数解释**：
    集群状态。
    **取值范围**：
    - CREATING：创建中。
    - AVAILABLE：可用。
    - UNAVAILABLE：不可用。
    - RESTORING：恢复中。
    - FROZEN： 普通冻结。
    - POLICE_FROZEN： 公安冻结。
  snapshot.cluster_task_status
    string    **参数解释**：
    集群任务状态。
    **取值范围**：
    不涉及。
  snapshot.support_fine_grained_cross_version_restore
    boolean    **参数解释**：
    是否支持细粒度跨版本恢复。
    **取值范围**：
    不涉及。
  snapshot.support_fine_grained_asymmetric_restore
    boolean    **参数解释**：
    是否支持细粒度异构恢复。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "snapshot": {
    "backup_device": "obs",
    "backup_key": "backup20160823_035923",
    "backup_level": "cluster",
    "bak_expected_start_time": "1471895963000",
    "bak_keep_day": 7,
    "bak_period": "0 0 2/8 ? * 2,3,4,5,6",
    "base_backup_key": "backup20160823_035923",
    "base_backup_name": "manual-snapshot",
    "cluster_id": "4f87d3c4-9e33-482f-b962-e23b30d1a18c",
    "cluster_name": "dwstest-813-320",
    "cluster_status": "AVAILABLE",
    "cluster_task_status": null,
    "datastore": {
      "type": "dws",
      "version": "8.2.1"
    },
    "db_user": "dbadmin",
    "description": "snapshot description",
    "fine_grained_backup": true,
    "fine_grained_backup_detail": {
      "database": "postgres",
      "schema_list": [
        "public",
        "test"
      ],
      "table_list": [
        "t1",
        "t2",
        "t3"
      ]
    },
    "finished": "2016-08-23T04:01:40Z",
    "guest_agent_version": "8.2.1.300",
    "id": "2a4d0f86-67cd-408a-8b66-017454fb7793",
    "name": "snapshot-1",
    "prior_backup_key": "FULL",
    "progress": "0",
    "size": 500,
    "started": "2016-08-23T03:59:23Z",
    "status": "AVAILABLE",
    "support_fine_grained_asymmetric_restore": true,
    "support_fine_grained_cross_version_restore": true,
    "support_inplace_restore": true,
    "total_backup_size": 21759308,
    "type": "MANUAL",
    "updated": "2016-08-23T04:01:23Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
