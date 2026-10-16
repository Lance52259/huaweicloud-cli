# ListClusterSnapshots

该接口用于查询集群快照列表。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/snapshots`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    分页单页大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于0。
    **默认取值**：
    不限制。
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    0
  --sort_dir
    optional    string    query    **参数解释**：
    排序规则。
    **约束限制**：
    不涉及。
    **取值范围**：
    asc：升序。
    desc：降序。
    **默认取值**：
    不涉及。
  --sort_key
    optional    string    query    **参数解释**：
    排序字段。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS ListClusterSnapshots --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListClusterSnapshots --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud DWS ListClusterSnapshots --cli-profile=profileName --cli-jsonInput=request.json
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
    快照创建的结束时间，格式为：ISO8601: YYYY-MM-DDThh:mm:ssZ。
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
    - RESTORING：恢复中。
    - FROZEN： 普通冻结。
    - POLICE_FROZEN： 公安冻结。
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
    快照对应的集群名称。
    **取值范围**：
    不涉及。
  snapshots.[N].updated
    string    **参数解释**：
    快照更新时间。
    **取值范围**：
    不涉及。
  snapshots.[N].type
    string    **参数解释**：
    快照类型。
    **取值范围**：
    MANUAL：手动快照。
    AUTO：自动快照。
  snapshots.[N].bak_expected_start_time
    string    **参数解释**：
    快照预计开始时间。
    **取值范围**：
    不涉及。
  snapshots.[N].bak_keep_day
    integer    **参数解释**：
    快照保留天数。
    **取值范围**：
    不涉及。
  snapshots.[N].bak_period
    string    **参数解释**：
    快照策略。
    **取值范围**：
    不涉及。
  snapshots.[N].db_user
    string    **参数解释**：
    数据库用户。
    **取值范围**：
    不涉及。
  snapshots.[N].progress
    string    **参数解释**：
    快照进度。
    **取值范围**：
    不涉及。
  snapshots.[N].backup_key
    string    **参数解释**：
    快照备份key。
    **取值范围**：
    不涉及。
  snapshots.[N].prior_backup_key
    string    **参数解释**：
    增量快照，使用的前一个快照备份key。
    **取值范围**：
    不涉及。
  snapshots.[N].base_backup_key
    string    **参数解释**：
    对应全量快照备份key。
    **取值范围**：
    不涉及。
  snapshots.[N].backup_device
    string    **参数解释**：
    备份介质。
    **取值范围**：
    不涉及。
  snapshots.[N].total_backup_size
    integer    **参数解释**：
    累计快照大小。
    **取值范围**：
    不涉及。
  snapshots.[N].base_backup_name
    string    **参数解释**：
    对应全量快照名称。
    **取值范围**：
    不涉及。
  snapshots.[N].support_inplace_restore
    boolean    **参数解释**：
    是否支持就地恢复。
    **取值范围**：
    不涉及。
  snapshots.[N].fine_grained_backup
    boolean    **参数解释**：
    是否是细粒度备份。
    **取值范围**：
    不涉及。
  snapshots.[N].backup_level
    string    **参数解释**：
    备份级别。
    **取值范围**：
    不涉及。
  snapshots.[N].fine_grained_backup_detail.database
    string    **参数解释**：
    数据库。
    **取值范围**：
    不涉及。
  snapshots.[N].fine_grained_backup_detail.schema_list.[N]
    array<string>    **参数解释**：
    模式列表。
    **取值范围**：
    不涉及。
  snapshots.[N].fine_grained_backup_detail.table_list.[N]
    array<string>    **参数解释**：
    表集合。
    **取值范围**：
    不涉及。
  snapshots.[N].guest_agent_version
    string    **参数解释**：
    guestAgent版本。
    **取值范围**：
    不涉及。
  snapshots.[N].cluster_status
    string    **参数解释**：
    集群状态。
    **取值范围**：
    - AVAILABLE：可用。
    - FAILED：不可用。
    - DELETING：删除中。
    - DELETE_FAILED：删除失败。
    - FROZEN：普通冻结。
    - POLICE_FROZEN：公安冻结。
  snapshots.[N].cluster_task_status
    string    **参数解释**：
    集群任务状态。
    **取值范围**：
    不涉及。
  project_id
    string    **参数解释**：
    项目ID。获取方法请参见[获取项目ID](dws_02_0011.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  cluster_id
    string    **参数解释**：
    集群ID。
    **取值范围**：
    36位UUID。
  count
    integer    **参数解释**：
    快照对象列表总数。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster_id": "e59d6b86-9072-46eb-a996-13f8b44994c1",
  "count": 1,
  "project_id": "2a4d0f86-67cd-408a-8b66-017454fb7793",
  "snapshots": [
    {
      "backup_device": "obs",
      "backup_key": "backup20221027_041552",
      "backup_level": "cluster",
      "bak_expected_start_time": "1666843740000",
      "bak_keep_day": 3,
      "bak_period": "0 9 4/8 ? * 2,3,4,5,6,7",
      "base_backup_key": "backup20221025_201556",
      "base_backup_name": "dws-test-20221025201427",
      "cluster_id": "e59d6b86-9072-46eb-a996-13f8b44994c1",
      "cluster_name": "test_1025_02",
      "cluster_status": "AVAILABLE",
      "cluster_task_status": null,
      "datastore": {
        "type": "dws",
        "version": "8.2.0"
      },
      "db_user": "dbadmin",
      "description": "",
      "fine_grained_backup": false,
      "fine_grained_backup_detail": {},
      "finished": "2026-07-13T07:51:59",
      "guest_agent_version": "8.2.0",
      "id": "2a4d0f86-67cd-408a-8b66-017454fb7793",
      "name": "snapshot-1",
      "prior_backup_key": "backup20221026_201555",
      "progress": "100",
      "size": 500,
      "started": "2026-07-13T07:45:00",
      "status": "AVAILABLE",
      "support_inplace_restore": true,
      "total_backup_size": 813475,
      "type": "MANUAL",
      "updated": "2022-10-27T04:18:57"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
