# BatchSetPolicy

- 批量设置同步策略，包括冲突策略、过滤DROP Datase、对象同步范围。
- 设置kafka同步策略

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/jobs/batch-sync-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us：英文
    - zh-cn：中文
    
    **默认取值**：
    
    en-us
  --jobs.[N].job_id
    required    string    body    **参数解释**：
    
    同步任务ID，用于唯一标识一个数据复制任务，在批量设置同步策略时指定需要设置策略的任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    UUID格式字符串。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].conflict_policy
    optional    string    body    **参数解释**：
    
    数据迁移过程中的冲突忽略策略，指定当目标库已存在相同数据时的处理方式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - stop：冲突失败，遇到冲突时停止任务
    - overwrite：冲突覆盖，用源库数据覆盖目标库已有数据
    - ignore：冲突忽略，跳过冲突数据继续迁移
    
    **默认取值**：
    
    不涉及
  --jobs.[N].ddl_topic
    optional    string    body    **参数解释**：
    
    存储DDL的Kafka Topic名称，指定DDL操作数据投递的目标Topic。
    
    **约束限制**：
    
    - Kafka为目标且ddl_trans为true时必填。
    - 取值必须为目标库已存在的Topic名称，确保Topic已存在。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].ddl_trans
    optional    boolean    body    **参数解释**：
    
    同步增量时是否同步DDL，指定增量同步阶段是否将源库的DDL操作同步到目标库。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：同步增量时同步DDL
    - false：同步增量时不同步DDL
    
    **默认取值**：
    
    不涉及
  --jobs.[N].export_snapshot
    optional    boolean    body    **参数解释**：
    
    PostgreSQL同步全量阶段是否使用快照模式导出，指定全量同步时是否采用快照方式导出源库数据。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：使用快照模式导出
    - false：不使用快照模式导出
    
    **默认取值**：
    
    false
  --jobs.[N].file_and_position
    optional    string    body    **参数解释**：
    
    源库日志位点，指定增量同步的起始位点。
    
    **约束限制**：
    
    - MySQL为源时，通过show master status命令获取源库位点，格式为：文件名.文件编号:事件位点。文件名只能为1-60个字符且不能包含特殊字符，文件编号只能为3-20个数字，binlog事件位置只能为1-20个数字，且总长度不能超过100个字符。
    - MongoDB为源时，位点需设置在oplog范围以内，格式为：timestamp:incre，timestamp和incre均为范围在1~2147483647之间的整数。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].filter_ddl_policy
    optional    string    body    **参数解释**：
    
    过滤DDL策略，指定增量同步过程中需要过滤的DDL操作类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - drop_database：过滤DROP DATABASE操作
    
    **默认取值**：
    
    不涉及
  --jobs.[N].gtid_set
    optional    string    body    **参数解释**：
    
    MySQL GTID集合，指定增量同步的GTID起始位点。
    
    **约束限制**：
    
    - MySQL为源的任务需要填写，通过show master status命令获取源库位点，根据提示填写Executed_Gtid_Set。
    - 如果源库为MySQL 5.5版本，则不支持使用同步任务。
    - 不能包含特殊字符和中文，且不能超过2048个字符。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].index_trans
    optional    boolean    body    **参数解释**：
    
    同步增量时是否同步索引，指定增量同步阶段是否将源库的索引变更同步到目标库。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：同步增量时同步索引
    - false：同步增量时不同步索引
    
    **默认取值**：
    
    不涉及
  --jobs.[N].is_fill_materialized_view
    optional    boolean    body    **参数解释**：
    
    PostgreSQL同步全量阶段是否填充物化视图，指定全量同步时是否将源库物化视图的数据填充到目标库。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：填充物化视图
    - false：不填充物化视图
    
    **默认取值**：
    
    false
  --jobs.[N].kafka_data_format
    optional    string    body    **参数解释**：
    
    投送到Kafka的数据格式，指定同步到Kafka的数据序列化方式。
    
    **约束限制**：
    
    - MySQL到Kafka、TaurusDB到Kafka同步支持json和json_c。
    - 其他引擎支持json和avro。
    
    **取值范围**：
    
    - json：JSON格式
    - avro：Avro格式
    
    **默认取值**：
    
    json
  --jobs.[N].partition_policy
    optional    string    body    **参数解释**：
    
    同步到Kafka Partition的策略，指定数据投递到Kafka分区的方式。
    
    **约束限制**：
    
    - 目标库为Kafka时必填。
    - partition_policy的可选取值受topic_policy约束：当topic_policy取0时可取0、1、2、3、4、5；当topic_policy取1时可取0、1、2、5；当topic_policy取2时可取0、1、2、3；当topic_policy取3时可取0、1；当topic_policy取4时可取0、1、3。
    
    **取值范围**：
    
    - 0：按库名.schema.表名的hash值投递到不同Partition
    - 1：全部投递到Partition 0
    - 2：按主键的hash值投递到不同Partition
    - 3：按库名.schema的hash值投递到不同Partition
    
    **默认取值**：
    
    不涉及
  --jobs.[N].partitions_num
    optional    string    body    **参数解释**：
    
    Partition个数，指定Kafka Topic的分区数量。
    
    **约束限制**：
    
    - topic_policy为1、2、3时需要填写。
    
    **取值范围**：
    
    1-2147483647
    
    **默认取值**：
    
    1
  --jobs.[N].replication_factor
    optional    string    body    **参数解释**：
    
    副本个数，指定Kafka Topic的副本数量。
    
    **约束限制**：
    
    - topic_policy为1、2、3时需要填写。
    
    **取值范围**：
    
    1-32767
    
    **默认取值**：
    
    1
  --jobs.[N].slot_name
    optional    string    body    **参数解释**：
    
    复制槽名称，指定PostgreSQL逻辑复制的复制槽标识。
    
    **约束限制**：
    
    - gaussdbv5ha-to-kafka主备任务必填。
    - PostgreSQL为源的单增量同步任务选填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].topic
    optional    string    body    **参数解释**：
    
    Kafka Topic名称，指定同步数据投递的目标Topic。
    
    **约束限制**：
    
    - topic_policy为0时必填。
    - 确保Topic已存在。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].topic_name_format
    optional    string    body    **参数解释**：
    
    Topic名字格式，指定自动生成Topic名称时使用的命名模板。
    
    **约束限制**：
    
    - topic_policy为1、2、3时需要填写。
    - PostgreSQL到Kafka、GaussDB集中式版到Kafka：topic_policy取1时支持database和schema变量，不填默认为$-$；取2时支持database变量，不填默认为$；取3时支持database、schema和tablename变量，不填默认为$-$-$。
    - Oracle到Kafka：topic_policy取1时支持schema和tablename变量，不填默认为$-$；取3时支持schema变量，不填默认为$。
    - MySQL到Kafka、TaurusDB到Kafka：topic_policy取1时支持database和tablename变量，不填默认为$-$。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].topic_policy
    optional    string    body    **参数解释**：
    
    同步Topic策略，指定Kafka目标库的Topic生成方式。
    
    **约束限制**：
    
    - 目标库为Kafka时必填。
    - 不同引擎类型支持的取值范围不同，详见取值范围说明。
    
    **取值范围**：
    
    - 0：集中投递到一个Topic
    - 1：按库名-schema-表名自动生成Topic名字（GaussDB集中式版到Kafka、PostgreSQL到Kafka按库名-schema-表名；MySQL到Kafka、TaurusDB到Kafka自动生成Topic；Oracle到Kafka按schema-表名）
    - 2：按库名自动生成Topic名字
    - 3：按库名-schema自动生成Topic名字（Oracle到Kafka按schema自动生成Topic）
    
    **默认取值**：
    
    不涉及
```

## 请求示例

1. 执行 `hcloud DRS BatchSetPolicy/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS BatchSetPolicy/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "jobs": [
      {
        "conflict_policy": "value",
        "ddl_topic": "value",
        "ddl_trans": true,
        "export_snapshot": true,
        "file_and_position": "value",
        "filter_ddl_policy": "value",
        "gtid_set": "value",
        "index_trans": true,
        "is_fill_materialized_view": true,
        "job_id": "value",
        "kafka_data_format": "value",
        "partition_policy": "value",
        "partitions_num": "value",
        "replication_factor": "value",
        "slot_name": "value",
        "topic": "value",
        "topic_name_format": "value",
        "topic_policy": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS BatchSetPolicy/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].id
    string    **参数解释**：
    
    设置同步策略的任务ID，用于标识策略设置结果对应的任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].status
    string    **参数解释**：
    
    策略设置结果状态，表示同步策略是否设置成功。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - success：设置成功
    - failed：设置失败
    
    **默认取值**：
    
    不涉及
  results.[N].error_code
    string    **参数解释**：
    
    错误码，当任务报错时返回的错误代码。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    格式为DRS.XXXXXX。
    
    **默认取值**：
    
    不涉及
  results.[N].error_msg
    string    **参数解释**：
    
    错误详细信息，当任务执行失败时返回的具体错误描述。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  count
    integer    **参数解释**：
    
    返回的任务信息总数，表示本次查询成功返回的任务数量，与results数组的长度一致。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "results": [
    {
      "id": "19557d51-1ee6-4507-97a6-8f69164jb201",
      "status": "success"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
