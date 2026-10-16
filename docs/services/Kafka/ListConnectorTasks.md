# ListConnectorTasks

查询Smart Connect任务列表。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/connector/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --limit
    optional    integer    query    当次查询返回的最大实例个数，默认值为10，取值范围为1~50。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，offset大于等于0。
```

## 请求示例

```bash
hcloud Kafka ListConnectorTasks --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tasks.[N].task_name
    string    **参数解释**：
    Smart Connect任务名称。
    **取值范围**：
    不涉及。
  tasks.[N].topics
    string    **参数解释**：
    Smart Connect任务配置的Topic。
    **取值范围**：
    不涉及。
  tasks.[N].topics_regex
    string    **参数解释**：
    Smart Connect任务配置的Topic正则表达式。
    **取值范围**：
    不涉及。
  tasks.[N].source_type
    string    **参数解释**：
    Smart Connect任务的源端类型。
    **取值范围**：
    - NONE：不配置。
    - KAFKA_REPLICATOR_SOURCE：Kafka数据复制。
  tasks.[N].source_task.current_cluster_name
    string    **参数解释**：
    当前Kafka实例别名。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  tasks.[N].source_task.cluster_name
    string    **参数解释**：
    对端Kafka实例别名。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  tasks.[N].source_task.user_name
    string    **参数解释**：
    对端Kafka用户名。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  tasks.[N].source_task.sasl_mechanism
    string    **参数解释**：
    对端Kafka认证机制。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - PLAIN
    - SCRAM-SHA-512
  tasks.[N].source_task.instance_id
    string    **参数解释**：
    对端Kafka实例ID。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  tasks.[N].source_task.bootstrap_servers
    string    **参数解释**：
    对端Kafka实例地址。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  tasks.[N].source_task.security_protocol
    string    **参数解释**：
    对端Kafka认证方式。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - PLAINTEXT：不开启SSL，明文传输。
    - SASL_SSL：采用SASL方式进行认证，数据通过SSL证书进行加密传输，安全性更高。
    - SASL_PLAINTEXT：采用SASL方式进行认证，数据通过明文传输，性能更好。
  tasks.[N].source_task.direction
    string    **参数解释**：
    同步方向。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - pull：拉取。
    - push：推送。
    - two-way：双向。
  tasks.[N].source_task.sync_consumer_offsets_enabled
    boolean    **参数解释**：
    是否同步消费进度。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - true：同步消费进度
    - false：不同步消费进度
  tasks.[N].source_task.replication_factor
    integer    **参数解释**：
    副本数。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  tasks.[N].source_task.task_num
    integer    **参数解释**：
    任务数。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  tasks.[N].source_task.rename_topic_enabled
    boolean    **参数解释**：
    是否重命名Topic。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - true：重命名Topic。
    - false：不进行重命名Topic。
  tasks.[N].source_task.provenance_header_enabled
    boolean    **参数解释**：
    是否添加来源header。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - true：添加来源header。
    - false：不添加来源header。
  tasks.[N].source_task.consumer_strategy
    string    **参数解释**：
    启动偏移量。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - latest：获取最新的数据。
    - earliest：获取最早的数据。
  tasks.[N].source_task.compression_type
    string    **参数解释**：
    压缩算法。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - none
    - gzip
    - snappy
    - lz4
    - zstd
  tasks.[N].source_task.topics_mapping
    string    **参数解释**：
    Topic映射。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  tasks.[N].sink_type
    string    **参数解释**：
    Smart Connect任务的目标端类型。
    **取值范围**：
    - NONE：不配置。
    - OBS_SINK：转储。
  tasks.[N].sink_task.consumer_strategy
    string    **参数解释**：
    转储启动偏移量。（仅目标端类型为OBS时会显示）
    **取值范围**：
    - latest：获取最新的数据。
    - earliest：获取最早的数据。
  tasks.[N].sink_task.destination_file_type
    string    **参数解释**：
    转储文件格式。当前只支持TEXT。（仅目标端类型为OBS时会显示）
    **取值范围**：
    TEXT。
  tasks.[N].sink_task.deliver_time_interval
    integer    **参数解释**：
    数据转储周期（秒）。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  tasks.[N].sink_task.obs_bucket_name
    string    **参数解释**：
    转储地址。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  tasks.[N].sink_task.obs_path
    string    **参数解释**：
    转储目录。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  tasks.[N].sink_task.partition_format
    string    **参数解释**：
    时间目录格式。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  tasks.[N].sink_task.record_delimiter
    string    **参数解释**：
    记录分行符。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  tasks.[N].sink_task.store_keys
    boolean    **参数解释**：
    存储Key。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  tasks.[N].sink_task.obs_part_size
    integer    **参数解释**：
    每个传输文件多大后就开始上传，单位为byte；默认值5242880。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  tasks.[N].sink_task.flush_size
    integer    **参数解释**：
    刷写数量。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  tasks.[N].sink_task.timezone
    string    **参数解释**：
    时区。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  tasks.[N].sink_task.schema_generator_class
    string    **参数解释**：
    schema_generator类，默认为"io.confluent.connect.storage.hive.schema.DefaultSchemaGenerator"。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  tasks.[N].sink_task.partitioner_class
    string    **参数解释**：
    partitioner类，默认"io.confluent.connect.storage.partitioner.TimeBasedPartitioner"。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  tasks.[N].sink_task.value_converter
    string    **参数解释**：
    值转换器，默认为"org.apache.kafka.connect.converters.ByteArrayConverter"。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  tasks.[N].sink_task.key_converter
    string    **参数解释**：
    键转换器，默认为"org.apache.kafka.connect.converters.ByteArrayConverter"。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  tasks.[N].sink_task.kv_delimiter
    string    **参数解释**：
    键值分隔符，默认为":"。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  tasks.[N].id
    string    **参数解释**：
    Smart Connect任务的id。
    **取值范围**：
    不涉及。
  tasks.[N].status
    string    **参数解释**：
    Smart Connect任务的状态。
    **取值范围**：
    - PAUSED：暂停。
    - RUNNING：运行中。
    - WAITING：等待中。
    - RESTARTING：重启中。
  tasks.[N].create_time
    integer    **参数解释**：
    Smart Connect任务的创建时间。
    **取值范围**：
    不涉及。
  total_number
    integer    Smart Connect任务数。
  max_tasks
    integer    Smart Connect最大任务数。
  quota_tasks
    integer    Smart Connect任务配额。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "max_tasks": 18,
  "quota_tasks": 18,
  "tasks": [
    {
      "create_time": 1708427753133,
      "id": "194917d0-****-****-****-********",
      "sink_task": null,
      "sink_type": "NONE",
      "source_task": {
        "bootstrap_servers": "192.168.45.58:9092,192.168.44.1:9092,192.168.41.230:9092,192.168.43.112:9092",
        "cluster_name": "B",
        "compression_type": "none",
        "consumer_strategy": "earliest",
        "current_cluster_name": "A",
        "direction": "pull",
        "instance_id": "59f6d088-****-****-****-********",
        "provenance_header_enabled": false,
        "rename_topic_enabled": false,
        "replication_factor": 3,
        "sasl_mechanism": "PLAIN",
        "security_protocol": "PLAINTEXT",
        "sync_consumer_offsets_enabled": false,
        "task_num": 2,
        "topics_mapping": "",
        "user_name": ""
      },
      "source_type": "KAFKA_REPLICATOR_SOURCE",
      "status": "RUNNING",
      "task_name": "smart-connect-1571576841",
      "topics": "topic-1643449744"
    },
    {
      "create_time": 1708565483911,
      "id": "3c0ac4d1-****-****-****-********",
      "sink_task": {
        "consumer_strategy": "earliest",
        "deliver_time_interval": 300,
        "destination_file_type": "TEXT",
        "flush_size": 1000000,
        "key_converter": "org.apache.kafka.connect.converters.ByteArrayConverter",
        "kv_delimiter": ":",
        "obs_bucket_name": "abcabc",
        "obs_part_size": 5242880,
        "obs_path": "obsTransfer-1810125534",
        "partition_format": "yyyy/MM/dd/HH/mm",
        "partitioner_class": "io.confluent.connect.storage.partitioner.TimeBasedPartitioner",
        "record_delimiter": "\\n",
        "schema_generator_class": "io.confluent.connect.storage.hive.schema.DefaultSchemaGenerator",
        "store_keys": false,
        "timezone": "Asia/Chongqing",
        "value_converter": "org.apache.kafka.connect.converters.ByteArrayConverter"
      },
      "sink_type": "OBS_SINK",
      "source_task": null,
      "source_type": "NONE",
      "status": "RUNNING",
      "task_name": "smart-connect-1",
      "topics_regex": "topic-obs*"
    }
  ],
  "total_number": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
