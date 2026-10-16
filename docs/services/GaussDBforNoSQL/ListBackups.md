# ListBackups

根据指定条件查询备份列表。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v4/{{project_id}}/backups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --backup_id
    optional    string    query    备份ID。
  --backup_type
    optional    string    query    **参数解释：**
    备份类型，大小写敏感。
    **约束限制：**
    不涉及。
    **取值范围：**
     - 取值为“Auto”，表示自动全量备份。
     - 取值为“Manual”，表示手动全量备份。
     - 当该字段未传入值时，默认只查询所有的全量备份(包含库表级)，包括自动全备备份和手动全量备份。
    **默认取值：**
    不涉及。
  --begin_time
    optional    string    query    **参数解释：**
    查询备份开始的时间，为yyyy-mm-ddThh:mm:ssZ字符串格式，T指某个时间的开始，Z指时区偏移量。
    **约束限制：**
    - “end_time”有值时，“begin_time”必选。
    **取值范围：**
    不涉及。
    **默认取值：**
    默认为空。
  --datastore_type
    optional    string    query    **参数解释：**
    数据库类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
     - cassandra
     - redis
     - mongodb
     - influxdb
  --end_time
    optional    string    query    **参数解释：**
    查询备份开始的结束时间，为yyyy-mm-ddThh:mm:ssZ字符串格式，T指某个时间的开始，Z指时区偏移量。
    **约束限制：**
    - “begin_time”有值时，“end_time”必选。
    **取值范围：**
    不涉及。
    **默认取值：**
    默认为空。
  --instance_id
    optional    string    query    **参数解释：**
    实例ID，可以调用“查询实例列表”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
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
    不传该参数时，默认查询前100条实例信息。
  --offset
    optional    integer    query    **参数解释：**
    索引位置偏移量，表示从指定project ID下最新的备份创建时间开始，按时间的先后顺序偏移offset条数据后查询对应的备份信息。
    **约束限制：**
    取值大于或等于0。
    **取值范围：**
    取值大于或等于0。
    **默认取值：**
    不传该参数时，查询偏移量默认为0，表示从最新的备份创建时间对应的备份开始查询。
  --type
    optional    string    query    **参数解释：**
    备份策略类型。
    **约束限制：**
    不涉及。
    **取值范围：**
     - Instance 表示查询实例级备份。
     - DatabaseTable 表示查询库表级备份。
    **默认取值：**
     Instance。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL ListBackups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL ListBackups --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "backup_id": "value",
    "backup_type": "value",
    "begin_time": "value",
    "datastore_type": "value",
    "end_time": "value",
    "instance_id": "value",
    "limit": 1,
    "offset": 1,
    "type": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL ListBackups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    备份总数量。
  backups.[N].id
    string    备份ID。
  backups.[N].description
    string    备份描述信息。
  backups.[N].instance_id
    string    备份所属的实例ID。
  backups.[N].instance_name
    string    备份所属的实例名称。
  backups.[N].datastore.type
    string    数据库类型。
  backups.[N].datastore.version
    string    数据库版本。
  backups.[N].name
    string    备份名称。
  backups.[N].type
    string    - 取值为“Auto”，表示自动全量备份。
    - 取值为“Manual”，表示手动全量备份。
  backups.[N].size
    number    备份大小，单位：KB。
  backups.[N].status
    string    备份状态。取值：
    - BUILDING：备份中。
    - COMPLETED：备份完成。
    - FAILED：备份失败。
  backups.[N].begin_time
    string    备份开始时间，为yyyy-mm-ddThh:mm:ssZ字符串格式，T指某个时间的开始，Z指时区偏移量。
  backups.[N].end_time
    string    备份结束时间，为yyyy-mm-ddThh:mm:ssZ字符串格式，T指某个时间的开始，Z指时区偏移量。
  backups.[N].database_tables.[N].database_name
    string    数据库名称。
  backups.[N].database_tables.[N].table_names.[N]
    array<string>    表名称列表。
    - table_names为空的时候，表示库级别查询。
    - table_names非空的时候，表示表级别查询。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backups": [
    {
      "begin_time": "2019-05-27T03:38:51+0000",
      "database_tables": [
        {
          "database_name": "DATABASE_X",
          "table_names": [
            "TABLE_A",
            "TABLE_B",
            "TABLE_C"
          ]
        },
        {
          "database_name": "DATABASE_Y",
          "table_names": null
        }
      ],
      "datastore": {
        "type": "cassandra",
        "version": "3.4"
      },
      "description": "backup description",
      "end_time": "2019-05-27T03:39:51+0000",
      "id": "43e4feaab48f11e89039fa163ebaa7e4br01",
      "instance_id": "43e4feaab48f11e89039fa163ebaa7e4br01",
      "instance_name": "cluster-test",
      "name": "backup-test",
      "size": 2803,
      "status": "COMPLETED",
      "type": "Auto"
    },
    {
      "begin_time": "2019-05-27T03:38:51+0000",
      "database_tables": [
        {
          "database_name": "DATABASE_X",
          "table_names": [
            "TABLE_A",
            "TABLE_B",
            "TABLE_C"
          ]
        },
        {
          "database_name": "DATABASE_Y",
          "table_names": null
        }
      ],
      "datastore": {
        "type": "cassandra",
        "version": "3.4"
      },
      "description": "backup description",
      "end_time": "2019-05-27T03:39:51+0000",
      "id": "43e4feaab48f11e89039fa163ebaa7e4br02",
      "instance_id": "43e4feaab48f11e89039fa163ebaa7e4br02",
      "instance_name": "cluster-test",
      "name": "backup-test-2",
      "size": 2803,
      "status": "COMPLETED",
      "type": "Manual"
    }
  ],
  "total_count": 4
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
