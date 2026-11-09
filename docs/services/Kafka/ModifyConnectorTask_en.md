# ModifyConnectorTask

This API is used to modify the Smart Connect task configuration.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instances/{{instance_id}}/connector/tasks/{{task_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**:
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --task_id
    required    string    path    **Definition**:
    Task ID. You can call the API for querying Smart Connect tasks to obtain the Smart Connect task ID. The Smart Connect task ID is in the response body.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --create_time
    optional    integer    body    **Definition**:
    Time when a Smart Connect task was created.
    **Range**:
    N/A
  --id
    optional    string    body    **Definition**:
    ID of a Smart Connect task.
    **Range**:
    N/A
  --sink_task.consumer_strategy
    optional    string    body    **Definition**:
    Dump start offset. (Displayed only when the target type is OBS.)
    **Range**:
    - **latest**: obtains the latest data.
    - **earliest**: obtains the earliest data.
  --sink_task.deliver_time_interval
    optional    integer    body    **Definition**:
    Dumping period (s). (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  --sink_task.destination_file_type
    optional    string    body    **Definition**
    Dump file format. Only text is supported. (Displayed only when the target type is OBS.)
    **Range**
    TEXT
  --sink_task.flush_size
    optional    integer    body    **Definition**:
    Size of flushed data. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  --sink_task.key_converter
    optional    string    body    **Definition**:
    Key converter. The default value is **org.apache.kafka.connect.converters.ByteArrayConverter**. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  --sink_task.kv_delimiter
    optional    string    body    **Definition**:
    Key-value delimiter. The default value is **:**. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  --sink_task.obs_bucket_name
    optional    string    body    **Definition**:
    Dumping address. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  --sink_task.obs_part_size
    optional    integer    body    **Definition**:
    Size (in bytes) of each file to be uploaded. The default value is **5242880**. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  --sink_task.obs_path
    optional    string    body    **Definition**:
    Dump directory. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  --sink_task.partition_format
    optional    string    body    **Definition**:
    Time directory format. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  --sink_task.partitioner_class
    optional    string    body    **Definition**:
    partitioner class. The default value is **io.confluent.connect.storage.partitioner.TimeBasedPartitioner**. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  --sink_task.record_delimiter
    optional    string    body    **Definition**:
    Line break. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  --sink_task.schema_generator_class
    optional    string    body    **Definition**:
    schema_generator class. The default value is **io.confluent.connect.storage.hive.schema.DefaultSchemaGenerator**. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  --sink_task.store_keys
    optional    boolean    body    **Definition**:
    Storage key. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  --sink_task.timezone
    optional    string    body    **Definition**:
    Time zone. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  --sink_task.value_converter
    optional    string    body    **Definition**:
    Value converter. The default value is **org.apache.kafka.connect.converters.ByteArrayConverter**. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  --sink_type
    optional    string    body    **Definition**:
    Target type of a Smart Connect task.
    **Range**:
    - **NONE**: none
    - **OBS_SINK**: dump
  --source_task.bootstrap_servers
    optional    string    body    **Definition**:
    Target Kafka instance address. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  --source_task.cluster_name
    optional    string    body    **Definition**:
    Target Kafka instance name. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  --source_task.compression_type
    optional    string    body    **Definition**:
    Compression algorithm. (Displayed only when the source type is Kafka.)
    **Range**:
    - **none**
    - **gzip**
    - **snappy**
    - **lz4**
    - **zstd**
  --source_task.consumer_strategy
    optional    string    body    **Definition**:
    Start offset. (Displayed only when the source type is Kafka.)
    **Range**:
    - **latest**: obtains the latest data.
    - **earliest**: obtains the earliest data.
  --source_task.current_cluster_name
    optional    string    body    **Definition**:
    Current Kafka instance name. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  --source_task.direction
    optional    string    body    **Definition**:
    Synchronization direction. (Displayed only when the source type is Kafka.)
    **Range**:
    - **pull**
    - **push**
    - **two-way**
  --source_task.instance_id
    optional    string    body    **Definition**:
    Target Kafka instance ID. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  --source_task.provenance_header_enabled
    optional    boolean    body    **Definition**:
    Whether to add the source header. (Displayed only when the source type is Kafka.)
    **Range**:
    - **true**: Yes
    - **false**: No
  --source_task.rename_topic_enabled
    optional    boolean    body    **Definition**:
    Whether to rename a topic. (Displayed only when the source type is Kafka.)
    **Range**:
    - **true**: Yes
    - **false**: No
  --source_task.replication_factor
    optional    integer    body    **Definition**:
    Number of replicas. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  --source_task.sasl_mechanism
    optional    string    body    **Definition**:
    Target Kafka authentication mode. (Displayed only when the source type is Kafka.)
    **Range**:
    - **PLAIN**
    - **SCRAM-SHA-512**
  --source_task.security_protocol
    optional    string    body    **Definition**:
    Target Kafka authentication mode. (Displayed only when the source type is Kafka.)
    **Range**:
    - **PLAINTEXT**: SSL is disabled and data is transmitted in plaintext.
    - **SASL_SSL**: SASL is used for authentication. Data is encrypted with an SSL certificate for high-security transmission.
    - **SASL_PLAINTEXT**: SASL is used for authentication. Data is transmitted in plaintext for better performance.
  --source_task.sync_consumer_offsets_enabled
    optional    boolean    body    **Definition**:
    Whether to synchronize the consumer offset. (Displayed only when the source type is Kafka.)
    **Range**:
    - **true**: Yes
    - **false**: No
  --source_task.task_num
    optional    integer    body    **Definition**:
    Number of tasks. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  --source_task.topics_mapping
    optional    string    body    **Definition**:
    Topic mapping. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  --source_task.user_name
    optional    string    body    **Definition**:
    Username of a target Kafka instance. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  --source_type
    optional    string    body    **Definition**:
    Source type of a Smart Connect task.
    **Range**:
    - **NONE**: none
    - **KAFKA_REPLICATOR_SOURCE**: Kafka data replication
  --status
    optional    string    body    **Definition**
    Status of a Smart Connect task.
    **Range**
    - **PAUSED**
    - **RUNNING**
    - **WAITING**
    - **RESTARTING**
  --task_name
    optional    string    body    **Definition**:
    Smart Connect task name.
    **Range**:
    N/A
  --topics
    optional    string    body    **Definition**:
    Topic of a Smart Connect task.
    **Range**:
    N/A
  --topics_regex
    optional    string    body    **Definition**:
    Topic regular expression of a Smart Connect task.
    **Range**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka ModifyConnectorTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka ModifyConnectorTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Kafka ModifyConnectorTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_name
    string    **Definition**:
    Smart Connect task name.
    **Range**:
    N/A
  topics
    string    **Definition**:
    Topic of a Smart Connect task.
    **Range**:
    N/A
  topics_regex
    string    **Definition**:
    Topic regular expression of a Smart Connect task.
    **Range**:
    N/A
  source_type
    string    **Definition**:
    Source type of a Smart Connect task.
    **Range**:
    - **NONE**: none
    - **KAFKA_REPLICATOR_SOURCE**: Kafka data replication
  source_task.current_cluster_name
    string    **Definition**:
    Current Kafka instance name. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  source_task.cluster_name
    string    **Definition**:
    Target Kafka instance name. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  source_task.user_name
    string    **Definition**:
    Username of a target Kafka instance. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  source_task.sasl_mechanism
    string    **Definition**:
    Target Kafka authentication mode. (Displayed only when the source type is Kafka.)
    **Range**:
    - **PLAIN**
    - **SCRAM-SHA-512**
  source_task.instance_id
    string    **Definition**:
    Target Kafka instance ID. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  source_task.bootstrap_servers
    string    **Definition**:
    Target Kafka instance address. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  source_task.security_protocol
    string    **Definition**:
    Target Kafka authentication mode. (Displayed only when the source type is Kafka.)
    **Range**:
    - **PLAINTEXT**: SSL is disabled and data is transmitted in plaintext.
    - **SASL_SSL**: SASL is used for authentication. Data is encrypted with an SSL certificate for high-security transmission.
    - **SASL_PLAINTEXT**: SASL is used for authentication. Data is transmitted in plaintext for better performance.
  source_task.direction
    string    **Definition**:
    Synchronization direction. (Displayed only when the source type is Kafka.)
    **Range**:
    - **pull**
    - **push**
    - **two-way**
  source_task.sync_consumer_offsets_enabled
    boolean    **Definition**:
    Whether to synchronize the consumer offset. (Displayed only when the source type is Kafka.)
    **Range**:
    - **true**: Yes
    - **false**: No
  source_task.replication_factor
    integer    **Definition**:
    Number of replicas. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  source_task.task_num
    integer    **Definition**:
    Number of tasks. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  source_task.rename_topic_enabled
    boolean    **Definition**:
    Whether to rename a topic. (Displayed only when the source type is Kafka.)
    **Range**:
    - **true**: Yes
    - **false**: No
  source_task.provenance_header_enabled
    boolean    **Definition**:
    Whether to add the source header. (Displayed only when the source type is Kafka.)
    **Range**:
    - **true**: Yes
    - **false**: No
  source_task.consumer_strategy
    string    **Definition**:
    Start offset. (Displayed only when the source type is Kafka.)
    **Range**:
    - **latest**: obtains the latest data.
    - **earliest**: obtains the earliest data.
  source_task.compression_type
    string    **Definition**:
    Compression algorithm. (Displayed only when the source type is Kafka.)
    **Range**:
    - **none**
    - **gzip**
    - **snappy**
    - **lz4**
    - **zstd**
  source_task.topics_mapping
    string    **Definition**:
    Topic mapping. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  sink_type
    string    **Definition**:
    Target type of a Smart Connect task.
    **Range**:
    - **NONE**: none
    - **OBS_SINK**: dump
  sink_task.consumer_strategy
    string    **Definition**:
    Dump start offset. (Displayed only when the target type is OBS.)
    **Range**:
    - **latest**: obtains the latest data.
    - **earliest**: obtains the earliest data.
  sink_task.destination_file_type
    string    **Definition**
    Dump file format. Only text is supported. (Displayed only when the target type is OBS.)
    **Range**
    TEXT
  sink_task.deliver_time_interval
    integer    **Definition**:
    Dumping period (s). (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  sink_task.obs_bucket_name
    string    **Definition**:
    Dumping address. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  sink_task.obs_path
    string    **Definition**:
    Dump directory. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  sink_task.partition_format
    string    **Definition**:
    Time directory format. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  sink_task.record_delimiter
    string    **Definition**:
    Line break. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  sink_task.store_keys
    boolean    **Definition**:
    Storage key. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  sink_task.obs_part_size
    integer    **Definition**:
    Size (in bytes) of each file to be uploaded. The default value is **5242880**. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  sink_task.flush_size
    integer    **Definition**:
    Size of flushed data. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  sink_task.timezone
    string    **Definition**:
    Time zone. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  sink_task.schema_generator_class
    string    **Definition**:
    schema_generator class. The default value is **io.confluent.connect.storage.hive.schema.DefaultSchemaGenerator**. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  sink_task.partitioner_class
    string    **Definition**:
    partitioner class. The default value is **io.confluent.connect.storage.partitioner.TimeBasedPartitioner**. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  sink_task.value_converter
    string    **Definition**:
    Value converter. The default value is **org.apache.kafka.connect.converters.ByteArrayConverter**. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  sink_task.key_converter
    string    **Definition**:
    Key converter. The default value is **org.apache.kafka.connect.converters.ByteArrayConverter**. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  sink_task.kv_delimiter
    string    **Definition**:
    Key-value delimiter. The default value is **:**. (Displayed only when the target type is OBS.)
    **Range**:
    N/A
  id
    string    **Definition**:
    ID of a Smart Connect task.
    **Range**:
    N/A
  status
    string    **Definition**
    Status of a Smart Connect task.
    **Range**
    - **PAUSED**
    - **RUNNING**
    - **WAITING**
    - **RESTARTING**
  create_time
    integer    **Definition**:
    Time when a Smart Connect task was created.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
