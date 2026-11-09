# ModifyConnectorTask

修改Smart Connect任务配置。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}/connector/tasks/{{task_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。获取方法如下：调用“查询所有实例列表”接口，从响应体中获取实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --task_id
    required    string    path    **参数解释**：
    任务ID。获取方法如下：调用“查询Smart Connect任务列表”接口，从响应体中获取Smart Connect任务ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --create_time
    optional    integer    body    **参数解释**：
    Smart Connect任务的创建时间。
    **取值范围**：
    不涉及。
  --id
    optional    string    body    **参数解释**：
    Smart Connect任务的id。
    **取值范围**：
    不涉及。
  --sink_task.consumer_strategy
    optional    string    body    **参数解释**：
    转储启动偏移量。（仅目标端类型为OBS时会显示）
    **取值范围**：
    - latest：获取最新的数据。
    - earliest：获取最早的数据。
  --sink_task.deliver_time_interval
    optional    integer    body    **参数解释**：
    数据转储周期（秒）。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  --sink_task.destination_file_type
    optional    string    body    **参数解释**：
    转储文件格式。当前只支持TEXT。（仅目标端类型为OBS时会显示）
    **取值范围**：
    TEXT。
  --sink_task.flush_size
    optional    integer    body    **参数解释**：
    刷写数量。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  --sink_task.key_converter
    optional    string    body    **参数解释**：
    键转换器，默认为"org.apache.kafka.connect.converters.ByteArrayConverter"。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  --sink_task.kv_delimiter
    optional    string    body    **参数解释**：
    键值分隔符，默认为":"。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  --sink_task.obs_bucket_name
    optional    string    body    **参数解释**：
    转储地址。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  --sink_task.obs_part_size
    optional    integer    body    **参数解释**：
    每个传输文件多大后就开始上传，单位为byte；默认值5242880。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  --sink_task.obs_path
    optional    string    body    **参数解释**：
    转储目录。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  --sink_task.partition_format
    optional    string    body    **参数解释**：
    时间目录格式。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  --sink_task.partitioner_class
    optional    string    body    **参数解释**：
    partitioner类，默认"io.confluent.connect.storage.partitioner.TimeBasedPartitioner"。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  --sink_task.record_delimiter
    optional    string    body    **参数解释**：
    记录分行符。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  --sink_task.schema_generator_class
    optional    string    body    **参数解释**：
    schema_generator类，默认为"io.confluent.connect.storage.hive.schema.DefaultSchemaGenerator"。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  --sink_task.store_keys
    optional    boolean    body    **参数解释**：
    存储Key。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  --sink_task.timezone
    optional    string    body    **参数解释**：
    时区。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  --sink_task.value_converter
    optional    string    body    **参数解释**：
    值转换器，默认为"org.apache.kafka.connect.converters.ByteArrayConverter"。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  --sink_type
    optional    string    body    **参数解释**：
    Smart Connect任务的目标端类型。
    **取值范围**：
    - NONE：不配置。
    - OBS_SINK：转储。
  --source_task.bootstrap_servers
    optional    string    body    **参数解释**：
    对端Kafka实例地址。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  --source_task.cluster_name
    optional    string    body    **参数解释**：
    对端Kafka实例别名。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  --source_task.compression_type
    optional    string    body    **参数解释**：
    压缩算法。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - none
    - gzip
    - snappy
    - lz4
    - zstd
  --source_task.consumer_strategy
    optional    string    body    **参数解释**：
    启动偏移量。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - latest：获取最新的数据。
    - earliest：获取最早的数据。
  --source_task.current_cluster_name
    optional    string    body    **参数解释**：
    当前Kafka实例别名。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  --source_task.direction
    optional    string    body    **参数解释**：
    同步方向。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - pull：拉取。
    - push：推送。
    - two-way：双向。
  --source_task.instance_id
    optional    string    body    **参数解释**：
    对端Kafka实例ID。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  --source_task.provenance_header_enabled
    optional    boolean    body    **参数解释**：
    是否添加来源header。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - true：添加来源header。
    - false：不添加来源header。
  --source_task.rename_topic_enabled
    optional    boolean    body    **参数解释**：
    是否重命名Topic。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - true：重命名Topic。
    - false：不进行重命名Topic。
  --source_task.replication_factor
    optional    integer    body    **参数解释**：
    副本数。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  --source_task.sasl_mechanism
    optional    string    body    **参数解释**：
    对端Kafka认证机制。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - PLAIN
    - SCRAM-SHA-512
  --source_task.security_protocol
    optional    string    body    **参数解释**：
    对端Kafka认证方式。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - PLAINTEXT：不开启SSL，明文传输。
    - SASL_SSL：采用SASL方式进行认证，数据通过SSL证书进行加密传输，安全性更高。
    - SASL_PLAINTEXT：采用SASL方式进行认证，数据通过明文传输，性能更好。
  --source_task.sync_consumer_offsets_enabled
    optional    boolean    body    **参数解释**：
    是否同步消费进度。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - true：同步消费进度
    - false：不同步消费进度
  --source_task.task_num
    optional    integer    body    **参数解释**：
    任务数。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  --source_task.topics_mapping
    optional    string    body    **参数解释**：
    Topic映射。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  --source_task.user_name
    optional    string    body    **参数解释**：
    对端Kafka用户名。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  --source_type
    optional    string    body    **参数解释**：
    Smart Connect任务的源端类型。
    **取值范围**：
    - NONE：不配置。
    - KAFKA_REPLICATOR_SOURCE：Kafka数据复制。
  --status
    optional    string    body    **参数解释**：
    Smart Connect任务的状态。
    **取值范围**：
    - PAUSED：暂停。
    - RUNNING：运行中。
    - WAITING：等待中。
    - RESTARTING：重启中。
  --task_name
    optional    string    body    **参数解释**：
    Smart Connect任务名称。
    **取值范围**：
    不涉及。
  --topics
    optional    string    body    **参数解释**：
    Smart Connect任务配置的Topic。
    **取值范围**：
    不涉及。
  --topics_regex
    optional    string    body    **参数解释**：
    Smart Connect任务配置的Topic正则表达式。
    **取值范围**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Kafka ModifyConnectorTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka ModifyConnectorTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "create_time": 0,
    "id": "string",
    "sink_task": {
      "consumer_strategy": "string",
      "deliver_time_interval": 0,
      "destination_file_type": "string",
      "flush_size": 0,
      "key_converter": "string",
      "kv_delimiter": "string",
      "obs_bucket_name": "string",
      "obs_part_size": 0,
      "obs_path": "string",
      "partition_format": "string",
      "partitioner_class": "string",
      "record_delimiter": "string",
      "schema_generator_class": "string",
      "store_keys": true,
      "timezone": "string",
      "value_converter": "string"
    },
    "sink_type": "string",
    "source_task": {
      "bootstrap_servers": "string",
      "cluster_name": "string",
      "compression_type": "string",
      "consumer_strategy": "string",
      "current_cluster_name": "string",
      "direction": "string",
      "instance_id": "string",
      "provenance_header_enabled": true,
      "rename_topic_enabled": true,
      "replication_factor": 0,
      "sasl_mechanism": "string",
      "security_protocol": "string",
      "sync_consumer_offsets_enabled": true,
      "task_num": 0,
      "topics_mapping": "string",
      "user_name": "string"
    },
    "source_type": "string",
    "status": "string",
    "task_name": "string",
    "topics": "string",
    "topics_regex": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "task_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Kafka ModifyConnectorTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_name
    string    **参数解释**：
    Smart Connect任务名称。
    **取值范围**：
    不涉及。
  topics
    string    **参数解释**：
    Smart Connect任务配置的Topic。
    **取值范围**：
    不涉及。
  topics_regex
    string    **参数解释**：
    Smart Connect任务配置的Topic正则表达式。
    **取值范围**：
    不涉及。
  source_type
    string    **参数解释**：
    Smart Connect任务的源端类型。
    **取值范围**：
    - NONE：不配置。
    - KAFKA_REPLICATOR_SOURCE：Kafka数据复制。
  source_task.current_cluster_name
    string    **参数解释**：
    当前Kafka实例别名。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  source_task.cluster_name
    string    **参数解释**：
    对端Kafka实例别名。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  source_task.user_name
    string    **参数解释**：
    对端Kafka用户名。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  source_task.sasl_mechanism
    string    **参数解释**：
    对端Kafka认证机制。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - PLAIN
    - SCRAM-SHA-512
  source_task.instance_id
    string    **参数解释**：
    对端Kafka实例ID。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  source_task.bootstrap_servers
    string    **参数解释**：
    对端Kafka实例地址。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  source_task.security_protocol
    string    **参数解释**：
    对端Kafka认证方式。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - PLAINTEXT：不开启SSL，明文传输。
    - SASL_SSL：采用SASL方式进行认证，数据通过SSL证书进行加密传输，安全性更高。
    - SASL_PLAINTEXT：采用SASL方式进行认证，数据通过明文传输，性能更好。
  source_task.direction
    string    **参数解释**：
    同步方向。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - pull：拉取。
    - push：推送。
    - two-way：双向。
  source_task.sync_consumer_offsets_enabled
    boolean    **参数解释**：
    是否同步消费进度。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - true：同步消费进度
    - false：不同步消费进度
  source_task.replication_factor
    integer    **参数解释**：
    副本数。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  source_task.task_num
    integer    **参数解释**：
    任务数。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  source_task.rename_topic_enabled
    boolean    **参数解释**：
    是否重命名Topic。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - true：重命名Topic。
    - false：不进行重命名Topic。
  source_task.provenance_header_enabled
    boolean    **参数解释**：
    是否添加来源header。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - true：添加来源header。
    - false：不添加来源header。
  source_task.consumer_strategy
    string    **参数解释**：
    启动偏移量。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - latest：获取最新的数据。
    - earliest：获取最早的数据。
  source_task.compression_type
    string    **参数解释**：
    压缩算法。（仅源端类型为Kafka时会显示）
    **取值范围**：
    - none
    - gzip
    - snappy
    - lz4
    - zstd
  source_task.topics_mapping
    string    **参数解释**：
    Topic映射。（仅源端类型为Kafka时会显示）
    **取值范围**：
    不涉及。
  sink_type
    string    **参数解释**：
    Smart Connect任务的目标端类型。
    **取值范围**：
    - NONE：不配置。
    - OBS_SINK：转储。
  sink_task.consumer_strategy
    string    **参数解释**：
    转储启动偏移量。（仅目标端类型为OBS时会显示）
    **取值范围**：
    - latest：获取最新的数据。
    - earliest：获取最早的数据。
  sink_task.destination_file_type
    string    **参数解释**：
    转储文件格式。当前只支持TEXT。（仅目标端类型为OBS时会显示）
    **取值范围**：
    TEXT。
  sink_task.deliver_time_interval
    integer    **参数解释**：
    数据转储周期（秒）。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  sink_task.obs_bucket_name
    string    **参数解释**：
    转储地址。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  sink_task.obs_path
    string    **参数解释**：
    转储目录。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  sink_task.partition_format
    string    **参数解释**：
    时间目录格式。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  sink_task.record_delimiter
    string    **参数解释**：
    记录分行符。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  sink_task.store_keys
    boolean    **参数解释**：
    存储Key。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  sink_task.obs_part_size
    integer    **参数解释**：
    每个传输文件多大后就开始上传，单位为byte；默认值5242880。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  sink_task.flush_size
    integer    **参数解释**：
    刷写数量。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  sink_task.timezone
    string    **参数解释**：
    时区。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  sink_task.schema_generator_class
    string    **参数解释**：
    schema_generator类，默认为"io.confluent.connect.storage.hive.schema.DefaultSchemaGenerator"。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  sink_task.partitioner_class
    string    **参数解释**：
    partitioner类，默认"io.confluent.connect.storage.partitioner.TimeBasedPartitioner"。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  sink_task.value_converter
    string    **参数解释**：
    值转换器，默认为"org.apache.kafka.connect.converters.ByteArrayConverter"。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  sink_task.key_converter
    string    **参数解释**：
    键转换器，默认为"org.apache.kafka.connect.converters.ByteArrayConverter"。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  sink_task.kv_delimiter
    string    **参数解释**：
    键值分隔符，默认为":"。（仅目标端类型为OBS时会显示）
    **取值范围**：
    不涉及。
  id
    string    **参数解释**：
    Smart Connect任务的id。
    **取值范围**：
    不涉及。
  status
    string    **参数解释**：
    Smart Connect任务的状态。
    **取值范围**：
    - PAUSED：暂停。
    - RUNNING：运行中。
    - WAITING：等待中。
    - RESTARTING：重启中。
  create_time
    integer    **参数解释**：
    Smart Connect任务的创建时间。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 1764301161335,
  "id": "5cf658a2-9157-4b35-b4e6-13ee7a23154b",
  "sink_task": null,
  "sink_type": "NONE",
  "source_task": {
    "bootstrap_servers": "192.168.111.91:9092,192.168.111.139:9092,192.168.111.193:9092",
    "cluster_name": "B",
    "compression_type": "gzip",
    "consumer_strategy": "earliest",
    "current_cluster_name": "A",
    "direction": "pull",
    "instance_id": "59d02e58-****-****-****-********",
    "provenance_header_enabled": true,
    "rename_topic_enabled": true,
    "replication_factor": 3,
    "sasl_mechanism": "PLAIN",
    "security_protocol": "PLAINTEXT",
    "sync_consumer_offsets_enabled": false,
    "task_num": 3,
    "topics_mapping": null,
    "user_name": ""
  },
  "source_type": "KAFKA_REPLICATOR_SOURCE",
  "status": "RUNNING",
  "task_name": "smart-connect-1460978305",
  "topics": "topic-1643449744"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
