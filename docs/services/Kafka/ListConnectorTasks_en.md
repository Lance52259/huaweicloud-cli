# ListConnectorTasks

This API is used to query Smart Connect tasks.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/connector/tasks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --limit
    optional    integer    query    Maximum number of instances returned in the current query. The default value is **10**. The value ranges from 1 to 50.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
```

## Examples

```bash
hcloud Kafka ListConnectorTasks --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tasks.[N].task_name
    string    **Definition**:
    Smart Connect task name.
    **Range**:
    N/A
  tasks.[N].topics
    string    **Definition**:
    Topic of a Smart Connect task.
    **Range**:
    N/A
  tasks.[N].topics_regex
    string    **Definition**:
    Topic regular expression of a Smart Connect task.
    **Range**:
    N/A
  tasks.[N].source_type
    string    **Definition**:
    Source type of a Smart Connect task.
    **Range**:
    - **NONE**: none
    - **KAFKA_REPLICATOR_SOURCE**: Kafka data replication
  tasks.[N].source_task.current_cluster_name
    string    **Definition**:
    Current Kafka instance name. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  tasks.[N].source_task.cluster_name
    string    **Definition**:
    Target Kafka instance name. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  tasks.[N].source_task.user_name
    string    **Definition**:
    Username of a target Kafka instance. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  tasks.[N].source_task.sasl_mechanism
    string    **Definition**:
    Target Kafka authentication mode. (Displayed only when the source type is Kafka.)
    **Range**:
    - **PLAIN**
    - **SCRAM-SHA-512**
  tasks.[N].source_task.instance_id
    string    **Definition**:
    Target Kafka instance ID. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  tasks.[N].source_task.bootstrap_servers
    string    **Definition**:
    Target Kafka instance address. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  tasks.[N].source_task.security_protocol
    string    **Definition**:
    Target Kafka authentication mode. (Displayed only when the source type is Kafka.)
    **Range**:
    - **PLAINTEXT**: SSL is disabled and data is transmitted in plaintext.
    - **SASL_SSL**: SASL is used for authentication. Data is encrypted with an SSL certificate for high-security transmission.
    - **SASL_PLAINTEXT**: SASL is used for authentication. Data is transmitted in plaintext for better performance.
  tasks.[N].source_task.direction
    string    **Definition**:
    Synchronization direction. (Displayed only when the source type is Kafka.)
    **Range**:
    - **pull**
    - **push**
    - **two-way**
  tasks.[N].source_task.sync_consumer_offsets_enabled
    boolean    **Definition**:
    Whether to synchronize the consumer offset. (Displayed only when the source type is Kafka.)
    **Range**:
    - **true**: Yes
    - **false**: No
  tasks.[N].source_task.replication_factor
    integer    **Definition**:
    Number of replicas. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  tasks.[N].source_task.task_num
    integer    **Definition**:
    Number of tasks. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  tasks.[N].source_task.rename_topic_enabled
    boolean    **Definition**:
    Whether to rename a topic. (Displayed only when the source type is Kafka.)
    **Range**:
    - **true**: Yes
    - **false**: No
  tasks.[N].source_task.provenance_header_enabled
    boolean    **Definition**:
    Whether to add the source header. (Displayed only when the source type is Kafka.)
    **Range**:
    - **true**: Yes
    - **false**: No
  tasks.[N].source_task.consumer_strategy
    string    **Definition**:
    Start offset. (Displayed only when the source type is Kafka.)
    **Range**:
    - **latest**: obtains the latest data.
    - **earliest**: obtains the earliest data.
  tasks.[N].source_task.compression_type
    string    **Definition**:
    Compression algorithm. (Displayed only when the source type is Kafka.)
    **Range**:
    - **none**
    - **gzip**
    - **snappy**
    - **lz4**
    - **zstd**
  tasks.[N].source_task.topics_mapping
    string    **Definition**:
    Topic mapping. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  tasks.[N].sink_type
    string    **Definition**:
    Target type of a Smart Connect task.
    **Range**:
    - **NONE**: none
    - **OBS_SINK**: dump
  tasks.[N].sink_task.consumer_strategy
    string    **Definition**:
    Dump start offset. (Displayed only when the target type is OBS.)
    **Range**:
    - **latest**: obtains the latest data.
    - **earliest**: obtains the earliest data.
  tasks.[N].sink_task.destination_file_type
    string    **Definition**
    Dump file format. Only text is supported. (Displayed only when the target type is OBS.)
    **Range**
    TEXT
  tasks.[N].sink_task.deliver_time_interval
    integer    **Definition**:
    Dumping period (s). (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  tasks.[N].sink_task.obs_bucket_name
    string    **Definition**:
    Dumping address. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  tasks.[N].sink_task.obs_path
    string    **Definition**:
    Dump directory. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  tasks.[N].sink_task.partition_format
    string    **Definition**:
    Time directory format. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  tasks.[N].sink_task.record_delimiter
    string    **Definition**:
    Line break. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  tasks.[N].sink_task.store_keys
    boolean    **Definition**:
    Storage key. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  tasks.[N].sink_task.obs_part_size
    integer    **Definition**:
    Size (in bytes) of each file to be uploaded. The default value is **5242880**. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  tasks.[N].sink_task.flush_size
    integer    **Definition**:
    Size of flushed data. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  tasks.[N].sink_task.timezone
    string    **Definition**:
    Time zone. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  tasks.[N].sink_task.schema_generator_class
    string    **Definition**:
    schema_generator class. The default value is **io.confluent.connect.storage.hive.schema.DefaultSchemaGenerator**. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  tasks.[N].sink_task.partitioner_class
    string    **Definition**:
    partitioner class. The default value is **io.confluent.connect.storage.partitioner.TimeBasedPartitioner**. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  tasks.[N].sink_task.value_converter
    string    **Definition**:
    Value converter. The default value is **org.apache.kafka.connect.converters.ByteArrayConverter**. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  tasks.[N].sink_task.key_converter
    string    **Definition**:
    Key converter. The default value is **org.apache.kafka.connect.converters.ByteArrayConverter**. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  tasks.[N].sink_task.kv_delimiter
    string    **Definition**:
    Key-value delimiter. The default value is **:**. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  tasks.[N].id
    string    **Definition**:
    ID of a Smart Connect task.
    **Range**:
    N/A
  tasks.[N].status
    string    **Definition**
    Status of a Smart Connect task.
    **Range**
    - **PAUSED**
    - **RUNNING**
    - **WAITING**
    - **RESTARTING**
  tasks.[N].create_time
    integer    **Definition**:
    Time when a Smart Connect task was created.
    **Range**:
    N/A
  total_number
    integer    Number of Smart Connect tasks.
  max_tasks
    integer    Maximum number of Smart Connect tasks.
  quota_tasks
    integer    Smart Connect task quota.
```

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
