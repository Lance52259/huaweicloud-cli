# ListBackups

根据指定条件查询备份列表。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/backups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --backup_description
    optional    string    query    **参数解释：**
    备份描述，支持模糊匹配。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --backup_id
    optional    string    query    **参数解释：**
    备份ID。
    **约束限制：**
    当该字段传入的备份ID归属为自动增量备份时，实例ID必传。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --backup_name
    optional    string    query    **参数解释：**
    备份名称，支持模糊匹配。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --backup_status
    optional    string    query    **参数解释：**
    备份状态。
    **约束限制：**
    不涉及。
    **取值范围：**
    - COMPLETED
    - BUILDING
    - FAILED
    
    **默认取值：**
    不涉及。
  --backup_type
    optional    string    query    **参数解释：**
    备份类型。
    **约束限制：**
    当该字段取值为“Incremental”时，实例ID必传。
    **取值范围：**
    - 取值为“Auto”，表示自动全量备份。
    - 取值为“Manual”，表示手动全量备份。
    - 取值为“Incremental”，表示自动增量备份。
    - 当该字段未传入值时，默认只查询所有的全量备份，包括自动全备备份和手动全量备份。当该字段取值为“Incremental”时，实例ID必传。
    
    **默认取值：**
    不涉及。
  --begin_time
    optional    string    query    **参数解释：**
    查询备份开始的时间，格式为“yyyy-mm-dd hh:mm:ss”。该时间为UTC时间。
    **约束限制：**
    “end_time”有值时，“begin_time”必选。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --end_time
    optional    string    query    **参数解释：**
    查询备份开始的结束时间，格式为“yyyy-mm-dd hh:mm:ss”。该时间为UTC时间。
    **约束限制：**
    “begin_time”有值时，“end_time”必选。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --instance_id
    optional    string    query    **参数解释：**
    实例ID，可以调用“查询实例列表和详情-QueryingInstancesandDetails”接口获取。如果未申请实例，可以调用“创建实例-CreatingaDBInstance”接口创建。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --instance_name
    optional    string    query    **参数解释：**
    实例名称，支持模糊匹配。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    **参数解释：**
    查询备份个数上限值。
    **约束限制：**
    不涉及。
    **取值范围：**
    1~100。
    **默认取值：**
    100。不传该参数时，默认查询前100条备份信息。
  --mode
    optional    string    query    **参数解释：**
    实例模式。
    **约束限制：**
    不涉及。
    **取值范围：**
    - Sharding
    - ReplicaSet
    - Single
    
    **默认取值：**
    不涉及。
  --offset
    optional    integer    query    **参数解释：**
    索引位置偏移量，表示从指定project ID下最新的备份创建时间开始，按时间的先后顺序偏移offset条数据后查询对应的备份信息。
    **约束限制：**
    不涉及。
    **取值范围：**
    大于或等于0。
    **默认取值：**
    0，表示从最新的备份创建时间对应的备份开始查询。
  --order_field
    optional    string    query    **参数解释：**
    排序字段。
    **约束限制：**
    “order_rule”有值时，“order_field”必选。
    **取值范围：**
    - name，备份名称。
    - instanceName，实例名称。
    - type，备份类型。
    - datastoreType，引擎类型。
    - beginTime，开始时间。
    - status，备份状态。
    
    **默认取值：**
    如果不传值，则默认根据备份开始时间，即响应参数的begin_time，倒序排序。
  --order_rule
    optional    string    query    **参数解释：**
    排序规则。
    **约束限制：**
    “order_field”有值时，“order_rule”必选。
    **取值范围：**
    - asc: 升序排序。
    - desc: 降序排序。
    
    **默认取值：**
    如果不传值，则默认根据备份开始时间，即响应参数的begin_time，倒序排序。
```

## 请求示例

1. 执行 `hcloud DDS ListBackups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS ListBackups --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "backup_description": "value",
    "backup_id": "value",
    "backup_name": "value",
    "backup_status": "value",
    "backup_type": "value",
    "begin_time": "value",
    "end_time": "value",
    "instance_id": "value",
    "instance_name": "value",
    "limit": 1,
    "mode": "value",
    "offset": 1,
    "order_field": "value",
    "order_rule": "value"
  }
}
```

```bash
hcloud DDS ListBackups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  backups.[N].id
    string    **参数解释：**
    备份ID。
    **取值范围：**
    不涉及。
  backups.[N].name
    string    **参数解释：**
    备份名称。
    **取值范围：**
    不涉及。
  backups.[N].instance_id
    string    **参数解释：**
    备份所属的实例ID，可以调用“查询实例列表”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
    **取值范围：**
    不涉及。
  backups.[N].instance_name
    string    **参数解释：**
    备份所属的实例名称。
    **取值范围：**
    不涉及。
  backups.[N].datastore.type
    string    **参数解释：**
    数据库引擎
    **取值范围：**
    DDS-Community。
  backups.[N].datastore.version
    string    **参数解释：**
    数据库版本。支持5.0、4.4、4.2、4.0、3.4版本。
    **取值范围：**
    取值为“5.0”、“4.4”、“4.2”、“4.0”、“3.4”。
  backups.[N].type
    string    **参数解释：**
    备份类型。
    **取值范围：**
    - 取值为“Auto”，表示自动全量备份。
    - 取值为“Manual”，表示手动全量备份。
    - 取值为“Incremental”，表示自动增量备份。
  backups.[N].begin_time
    string    **参数解释：**
    备份开始时间，格式为“yyyy-mm-dd hh:mm:ss”。该时间为UTC时间。
    **取值范围：**
    不涉及。
  backups.[N].end_time
    string    **参数解释：**
    备份结束时间，格式为“yyyy-mm-dd hh:mm:ss”。该时间为UTC时间。
    **取值范围：**
    不涉及。
  backups.[N].status
    string    **参数解释：**
    备份状态。
    **取值范围：**
    - BUILDING：备份中。
    - COMPLETED：备份完成。
    - FAILED：备份失败。
    - DISABLED：备份删除中。
  backups.[N].size
    integer    **参数解释：**
    备份大小，单位：KB。
    **取值范围：**
    不涉及。
  backups.[N].description
    string    **参数解释：**
    备份描述。
    **取值范围：**
    不涉及。
  backups.[N].instance_status
    string    **参数解释：**
    实例状态。
    **取值范围：**
    - normal，表示实例正常。
    - abnormal，表示实例异常。
    - creating，表示实例创建中。
    - frozen，表示实例被冻结。
    - data_disk_full，表示存储空间满。
    - enlargefail，表示实例扩容节点个数失败。
  backups.[N].instance_mode
    string    **参数解释：**
    实例模式。
    **取值范围：**
    - Sharding
    - ReplicaSet
    - Single
  backups.[N].is_instance_restoring
    boolean    **参数解释：**
    当前实例是否处于恢复中或者恢复检查中。
    **取值范围：**
    - true，表示实例处于恢复中或者恢复检查中，不允许删除该实例备份。
    - false，当前实例未处于恢复中或者恢复检查中，允许删除该实例备份。
  backups.[N].backup_method
    string    **参数解释：**
    备份方式。
    **取值范围：**
    - Snapshot，快照备份。
    - Physical，物理备份。
    - Logical，逻辑备份。
    - Incremental，增量备份。
  backups.[N].kms_enable
    boolean    **参数解释：**
    是否开启kms加密。
    **取值范围：**
    - true，已开启kms加密。
    - false，未开启kms加密。
  backups.[N].deletable
    boolean    **参数解释：**
    是否支持删除该备份。当全备策略存在时，不允许删除自动备份。手动备份允许删除。
    **取值范围：**
    - true，允许删除该备份。
    - false，不允许删除该备份。
  total_count
    integer    **参数解释：**
    总记录数。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backups": [
    {
      "backup_method": "Physical",
      "begin_time": "2025-12-16 18:40:06",
      "datastore": {
        "type": "DDS-Community",
        "version": 4
      },
      "deletable": false,
      "description": "backup description",
      "end_time": "2025-12-16 18:43:11",
      "id ": "3ed665f1aba54201b5ca58372144f61fbr02",
      "instance_id": "078c25598b1940abae1524bfa0988f63in02",
      "instance_mode": "Sharding",
      "instance_name": "cluster-test",
      "instance_status": "normal",
      "is_instance_restoring": false,
      "kms_enable": false,
      "name": "backup-test",
      "size": 403048,
      "status": "COMPLETED",
      "type": "Auto"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
