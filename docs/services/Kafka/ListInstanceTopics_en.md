# ListInstanceTopics

This API is used to query details about topics of a Kafka instance.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/topics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
  --limit
    optional    string    query    **Definition**
    Maximum number of instances that can be returned in a query.
    **Constraints**
    N/A
    **Range**
    0–200
    **Default Value**
    50
  --offset
    optional    string    query    **Definition**:
    Offset, which is the position where the query starts.
    **Constraints**:
    N/A
    **Range**:
    ≥ 0
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud Kafka ListInstanceTopics --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Definition**:
    Total number of topics.
    **Range**:
    N/A
  size
    integer    **Definition**:
    Indicates the maximum number of records to be displayed on a page.
    **Range**:
    N/A
  remain_partitions
    integer    **Definition**:
    Number of remaining partitions.
    **Range**:
    N/A
  max_partitions
    integer    **Definition**:
    Total number of partitions.
    **Range**:
    N/A
  topic_max_partitions
    integer    **Definition**:
    Maximum number of partitions in a single topic.
    **Range**:
    N/A
  topics.[N].policiesOnly
    boolean    **Definition**:
    Whether a policy is default.
    **Range**:
    - **true**: Yes
    - **false**: No
  topics.[N].name
    string    **Definition**:
    Topic name.
    **Range**:
    N/A
  topics.[N].replication
    integer    **Definition**:
    Number of replicas, which is configured to ensure data reliability.
    **Range**:
    N/A
  topics.[N].partition
    integer    **Definition**:
    Number of topic partitions, which is used to set the number of concurrently consumed messages.
    **Range**:
    N/A
  topics.[N].retention_time
    integer    **Definition**:
    Retention period of a message.
    **Range**:
    0–720
  topics.[N].sync_replication
    boolean    **Definition**:
    Whether to enable synchronous replication. This function is disabled by default.
    **Range**:
    - **true**: Yes. The **acks** parameter on the producer client must be set to **–1**. Otherwise, this parameter does not take effect.
    - **false**: No.
  topics.[N].sync_message_flush
    boolean    **Definition**:
    Whether synchronous flushing is enabled. The default value is false. Synchronous flushing compromises performance.
    **Range**:
    - **true**: Yes
    - **false**: No
  topics.[N].external_configs
    object    **Definition**:
    Extended configuration.
  topics.[N].topic_type
    integer    **Definition**:
    Topic type.
    **Range**:
    - **0**: common topic
    - **1**: system (internal) topic
  topics.[N].topic_other_configs.[N].name
    string    **Definition**:
    Configuration name.
    **Range**:
    N/A
  topics.[N].topic_other_configs.[N].valid_values
    string    **Definition**:
    Valid value.
    **Range**:
    N/A
  topics.[N].topic_other_configs.[N].default_value
    string    **Definition**:
    Default value.
    **Range**:
    N/A
  topics.[N].topic_other_configs.[N].config_type
    string    **Definition**:
    Configuration type.
    **Range**:
    - **dynamic**
    - **static**
  topics.[N].topic_other_configs.[N].value
    string    **Definition**:
    Configuration value.
    **Range**:
    N/A
  topics.[N].topic_other_configs.[N].value_type
    string    **Definition**
    Configuration value type.
    **Range**
    - **string**
    - **integer**
    - **enum**
  topics.[N].topic_desc
    string    **Definition**:
    Topic description.
    **Range**:
    N/A
  topics.[N].created_at
    integer    **Definition**:
    Topic creation time.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "max_partitions": 300,
  "remain_partitions": 294,
  "size": 0,
  "topic_max_partitions": 200,
  "topics": [
    {
      "created_at": 1688112779916,
      "external_configs": {},
      "name": "Topic-test01",
      "partition": 3,
      "policiesOnly": false,
      "replication": 3,
      "retention_time": 72,
      "sync_message_flush": false,
      "sync_replication": false,
      "topic_desc": "This is a test topic",
      "topic_other_configs": [
        {
          "config_type": "dynamic",
          "default_value": "10485760",
          "name": "max.message.bytes",
          "valid_values": "[0...10485760]",
          "value": "10485760",
          "value_type": "integer"
        },
        {
          "config_type": "dynamic",
          "default_value": "LogAppendTime",
          "name": "message.timestamp.type",
          "valid_values": "[CreateTime, LogAppendTime]",
          "value": "LogAppendTime",
          "value_type": "string"
        }
      ],
      "topic_type": 0
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
