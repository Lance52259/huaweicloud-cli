# CreateConnectorTask

This API is used to create a Smart Connect task.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/connector/tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --sink_task.access_key
    optional    string    body    AK: access key ID. (Mandatory only when the target type is OBS.)
  --sink_task.consumer_strategy
    optional    string    body    Start offset. **latest**: Obtain the latest data; **earliest**: Obtain the earliest data. (Mandatory only when the target type is OBS.)
  --sink_task.deliver_time_interval
    optional    integer    body    Data dumping intervals, in seconds. The default interval is 300s. (Mandatory only when the target type is OBS.)
  --sink_task.destination_file_type
    optional    string    body    **Definition**
    Dump file format. Only text is supported. (Displayed only when the target type is OBS.)
    **Range**
    TEXT
  --sink_task.obs_bucket_name
    optional    string    body    Dumping address, which is the OBS bucket used to store the topic data. (Mandatory only when the target type is OBS.)
  --sink_task.obs_path
    optional    string    body    Dumping directory, which is the directory for storing topic files dumped to OBS. Use slashes (/) to separate directory levels. (Mandatory only when the target type is OBS.)
  --sink_task.partition_format
    optional    string    body    Time directory format. (Mandatory only when the target type is OBS.)
      - **yyyy**: year.
      - **yyyy/MM**: year and month.
      - **yyyy/MM/dd**: year, month, and day.
      - **yyyy/MM/dd/HH**: year, month, day, and hour.
      - **yyyy/MM/dd/HH/mm**: year, month, day, hour, and minute.
  --sink_task.record_delimiter
    optional    string    body    Line break, which is used to separate the user data that is written into the dump file. (Mandatory only when the target type is OBS.)
    
    Range:
      - Comma (,)
      - Semicolon (;)
      - Vertical bar (|)
      - Newline (\n)
      - NULL
  --sink_task.secret_key
    optional    string    body    SK: secret access key used together with the access key ID. (Mandatory only when the target type is OBS.)
  --sink_task.store_keys
    optional    boolean    body    Specifies whether to dump keys. (Mandatory only when the target type is OBS.)
  --sink_type
    optional    string    body    **Definition**
    Target type of a Smart Connect task.
    **Constraints**
    N/A
    **Range**
    - **OBS_SINK**: dump
    - **NONE**
    **Default Value**
    N/A
  --source_task.bootstrap_servers
    optional    string    body    Target Kafka instance address. (Mandatory only when the source type is Kafka. Specify either **instance_id** or **bootstrap_servers**.)
  --source_task.cluster_name
    optional    string    body    Target Kafka instance name. (Mandatory only when the source type is Kafka.)
  --source_task.compression_type
    optional    string    body    **Definition**
    Compression algorithm. (Displayed only when the source type is Kafka.)
    **Constraints**
    N/A
    **Range**
    - **none**
    - **gzip**
    - **snappy**
    - **lz4**
    - **zstd**
    **Default Value**
    N/A
  --source_task.consumer_strategy
    optional    string    body    Start offset. **latest**: Obtain the latest data; **earliest**: Obtain the earliest data. (Mandatory only when the source type is Kafka.)
  --source_task.current_cluster_name
    optional    string    body    Current Kafka instance name. (Mandatory only when the source type is Kafka.)
  --source_task.direction
    optional    string    body    Sync direction: **pull** replicates data from the target Kafka instance to the current one; **push** replicates data from the source Kafka instance to the target one; **two-way** replicates data from the source and target Kafka instance data to each other. (Mandatory only when the source type is Kafka.)
  --source_task.instance_id
    optional    string    body    Target Kafka instance ID. (Mandatory only when the source type is Kafka. Specify either **instance_id** or **bootstrap_servers**.)
  --source_task.password
    optional    string    body    Password set when SASL_SSL was enabled for a target Kafka instance, or when a SASL_SSL user was created. (Mandatory only when the source type is Kafka and the target Kafka authentication mode is **SASL_SSL**.)
  --source_task.provenance_header_enabled
    optional    boolean    body    The target topic receives the replicated messages. The message header contains the message source. If you select **Both** for **Sync Direction**, enable **Add Source Header** to prevent infinite replication. (Mandatory only when the source type is Kafka.)
  --source_task.rename_topic_enabled
    optional    boolean    body    Indicates whether to rename a topic. If yes, add the alias of the source Kafka instance before the target topic name to form a new name of the target topic. (Mandatory only when the source type is Kafka.)
  --source_task.replication_factor
    optional    integer    body    Number of topic replicas when a topic is automatically created in the peer instance. The value of this parameter cannot exceed the number of brokers in the peer instance. This parameter overrides the **default.replication.factor** parameter configured in the target instance. (Mandatory only when the source type is Kafka.)
  --source_task.sasl_mechanism
    optional    string    body    Target Kafka authentication mode. (Mandatory only when the source type is Kafka and the authentication mode is **SASL_SSL**.)
  --source_task.security_protocol
    optional    string    body    Target Kafka authentication. (Mandatory only when the source type is Kafka).
    There are two authentication modes:
      - **SASL_SSL**: SASL_SSL is enabled.
      - **PLAINTEXT**: SASL_SSL is disabled.
  --source_task.sync_consumer_offsets_enabled
    optional    boolean    body    Indicates whether to sync the consumption progress. (Mandatory only when the source type is Kafka.)
  --source_task.task_num
    optional    integer    body    Number of data replication tasks. The default value is **2**. You are advised to use the default value. If the sync direction is set to two-way, the actual number of tasks will be twice the number of tasks you configure here. (Mandatory only when the source type is Kafka.)
  --source_task.topics_mapping
    optional    string    body    Topic mapping, which is used to customize the target topic name. **Rename Topic** and **Topic Mapping** cannot be configured at the same time. Topic mapping format: *source topic*:*target topic*. Use commas (,) to separate multiple topic mappings, for example, **topic-sc-1:topic-sc-2,topic-sc-3:topic-sc-4**. (Mandatory only when the source type is Kafka.)
  --source_task.user_name
    optional    string    body    Username set when SASL_SSL was enabled for a target Kafka instance, or when a SASL_SSL user was created. (Mandatory only when the source type is Kafka and the target Kafka authentication mode is **SASL_SSL**.)
  --source_type
    optional    string    body    **Definition**
    Source type of a Smart Connect task.
    **Constraints**
    N/A
    **Range**
    - **KAFKA_REPLICATOR_SOURCE**: Kafka data replication
    - **NONE**
    **Default Value**
    N/A
  --start_later
    optional    boolean    body    Indicates whether to start a task later. **false**: to create a task and start immediately; **true**: to create a task and manually start it later in the task list.
  --task_name
    optional    string    body    Smart Connect task name.
  --topics
    optional    string    body    Topic of a Smart Connect task.
  --topics_regex
    optional    string    body    Regular expression of the topic of a Smart Connect task.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka CreateConnectorTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka CreateConnectorTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "sink_task": {
      "access_key": "string",
      "consumer_strategy": "string",
      "deliver_time_interval": 0,
      "destination_file_type": "string",
      "obs_bucket_name": "string",
      "obs_path": "string",
      "partition_format": "string",
      "record_delimiter": "string",
      "secret_key": "string",
      "store_keys": true
    },
    "sink_type": "OBS_SINK",
    "source_task": {
      "bootstrap_servers": "string",
      "cluster_name": "string",
      "compression_type": "string",
      "consumer_strategy": "string",
      "current_cluster_name": "string",
      "direction": "string",
      "instance_id": "string",
      "password": "string",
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
    "source_type": "KAFKA_REPLICATOR_SOURCE",
    "start_later": true,
    "task_name": "string",
    "topics": "string",
    "topics_regex": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Kafka CreateConnectorTask --cli-profile=profileName --cli-jsonInput=request.json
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
  "task_name": "smart-connect-121248117",
  "topics": "topic-1643449744"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
