# ListSnapshots

该接口用于查询快照列表。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/snapshots`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud DWS ListSnapshots --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  snapshots.[N].id
    string    **参数解释**：
    快照ID。
    **取值范围**：
    不涉及。
  snapshots.[N].name
    string    **参数解释**：
    快照名称。
    **取值范围**：
    不涉及。
  snapshots.[N].description
    string    **参数解释**：
    快照描述。
    **取值范围**：
    不涉及。
  snapshots.[N].started
    string    **参数解释**：
    快照创建的日期时间，格式为 ISO8601: YYYY-MM-DDThh:mm:ssZ。
    **取值范围**：
    不涉及。
  snapshots.[N].finished
    string    **参数解释**：
    快照完成的日期时间，格式为 ISO8601: YYYY-MM-DDThh:mm:ssZ。
    **取值范围**：
    不涉及。
  snapshots.[N].size
    number    **参数解释**：
    快照大小，单位 GB。
    **取值范围**：
    不涉及。
  snapshots.[N].status
    string    **参数解释**：
    快照状态。
    **取值范围**：
    - CREATING：创建中。
    - AVAILABLE：可用。
    - UNAVAILABLE：不可用。
    - FROZEN： 普通冻结。
    - POLICE_FROZEN： 公安冻结。
  snapshots.[N].type
    string    **参数解释**：
    快照创建类型。
    **取值范围**：
    - AUTO: 自动。
    - MANUAL: 手动。
  snapshots.[N].cluster_id
    string    **参数解释**：
    快照对应的集群ID。
    **取值范围**：
    不涉及。
  snapshots.[N].datastore.type
    string    **参数解释**：
    集群类型。
    **取值范围**：
    - dws: dws存算一体。
    - dws3.0: dws存算分离。
    - hybrid: dws实时数仓。
  snapshots.[N].datastore.version
    string    **参数解释**：
    集群版本。
    **取值范围**：
    不涉及。
  snapshots.[N].cluster_name
    string    **参数解释**：
    集群名称。
    **取值范围**：
    不涉及。
  snapshots.[N].updated
    string    **参数解释**：
    更新时间。
    **取值范围**：
    不涉及。
  snapshots.[N].bak_expected_start_time
    string    **参数解释**：
    快照期待开始执行时间。
    **取值范围**：
    不涉及。
  snapshots.[N].bak_keep_day
    integer    **参数解释**：
    保存天数。
    **取值范围**：
    不涉及。
  snapshots.[N].bak_period
    string    **参数解释**：
    备份周期。
    **取值范围**：
    不涉及。
  snapshots.[N].db_user
    string    **参数解释**：
    数据库用户名。
    **取值范围**：
    不涉及。
  snapshots.[N].progress
    string    **参数解释**：
    进度。
    **取值范围**：
    不涉及。
  snapshots.[N].backup_key
    string    **参数解释**：
    备份产生的Key。
    **取值范围**：
    不涉及。
  snapshots.[N].prior_backup_key
    string    **参数解释**：
    增量快照使用前一个快照的backup_key。当取值为FULL时表示这是一个全量快照。
    **取值范围**：
    不涉及。
  snapshots.[N].base_backup_key
    string    **参数解释**：
    对应全量快照的backup_key。
    **取值范围**：
    不涉及。
  snapshots.[N].backup_device
    string    **参数解释**：
    备份介质。
    **取值范围**：
    不涉及。
  snapshots.[N].total_backup_size
    integer    **参数解释**：
    总备份文件大小。
    **取值范围**：
    不涉及。
  snapshots.[N].base_backup_name
    string    **参数解释**：
    对应全量快照名称。
    **取值范围**：
    不涉及。
  snapshots.[N].support_inplace_restore
    boolean    **参数解释**：
    是否支持备份到当前集群。
    **取值范围**：
    不涉及。
  snapshots.[N].fine_grained_backup
    boolean    **参数解释**：
    是否支持细粒度备份。
    **取值范围**：
    不涉及。
  snapshots.[N].backup_level
    string    **参数解释**：
    备份等级。
    **取值范围**：
    - cluster：集群级
    - schema：schema级
    - table：表级
  snapshots.[N].fine_grained_backup_detail.database
    string    **参数解释**：
    数据库名称。
    **取值范围**：
    不涉及。
  snapshots.[N].fine_grained_backup_detail.schema_list.[N]
    array<string>    **参数解释**：
    数据库模式列表。
    **取值范围**：
    不涉及。
  snapshots.[N].fine_grained_backup_detail.table_list.[N]
    array<string>    **参数解释**：
    数据库表列表。
    **取值范围**：
    不涉及。
  snapshots.[N].guest_agent_version
    string    **参数解释**：
    agent版本。
    **取值范围**：
    不涉及。
  snapshots.[N].cluster_status
    string    **参数解释**：
    集群状态。
    **取值范围**：
    不涉及。
  snapshots.[N].cluster_task_status
    string    **参数解释**：
    集群任务状态。
    **取值范围**：
    不涉及。
  snapshots.[N].support_fine_grained_cross_version_restore
    boolean    **参数解释**：
    是否支持细粒度跨版本恢复。
    **取值范围**：
    不涉及。
  snapshots.[N].support_fine_grained_asymmetric_restore
    boolean    **参数解释**：
    是否支持细粒度异构恢复。
    **取值范围**：
    不涉及。
  count
    integer    **参数解释**：
    列表总数。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "snapshots": [
    {
      "backup_device": "obs",
      "backup_key": "backup20160823_035927",
      "backup_level": "cluster",
      "bak_expected_start_time": "1471895963000",
      "bak_keep_day": 7,
      "bak_period": "0 0 2/8 ? * 2,3,4,5,6",
      "base_backup_key": "backup20160823_035927",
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
      "description": "",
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
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
