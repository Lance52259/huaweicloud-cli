# ShowInstanceTopicDetail

This API is used to query topic details of a Kafka instance. (Up to 1s for each instance call)

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/management/topics/{{topic}}`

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
  --topic
    required    string    path    **Definition**:
    Topic name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud Kafka ShowInstanceTopicDetail --cli-profile=profileName --project_id=value --instance_id=value --topic=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  topic
    string    **Definition**:
    Topic name.
    **Range**:
    N/A
  partitions.[N].partition
    integer    **Definition**:
    Partition ID.
    **Range**:
    N/A
  partitions.[N].leader
    integer    **Definition**:
    ID of the broker where the leader replica resides.
    **Range**:
    N/A
  partitions.[N].leo
    integer    **Definition**:
    LEO of the partition leader replica.
    **Range**:
    N/A
  partitions.[N].hw
    integer    **Definition**:
    High watermark (HW) of the partition.
    **Range**:
    N/A
  partitions.[N].lso
    integer    **Definition**:
    Log start offset (LSO) of the partition leader replica.
    **Range**:
    N/A
  partitions.[N].last_update_timestamp
    integer    **Definition**:
    Time when the last message was written to the partition.
    
    The value is a Unix timestamp.
    
    Unit: millisecond
    **Range**:
    N/A
  partitions.[N].replicas.[N].broker
    integer    **Definition**:
    ID of the broker where the replica resides.
    **Range**:
    N/A
  partitions.[N].replicas.[N].leader
    boolean    **Definition**:
    Whether the replica is the leader.
    **Range**:
    - **true**: Yes
    - **false**: No
  partitions.[N].replicas.[N].in_sync
    boolean    **Definition**:
    Whether the replica is in the ISR.
    **Range**:
    - **true**: Yes
    - **false**: No
  partitions.[N].replicas.[N].size
    integer    **Definition**:
    Current log size of the replica. Unit: byte
    **Range**:
    N/A
  partitions.[N].replicas.[N].lag
    integer    **Definition**:
    Number of messages that lag behind the high watermark in the replica.
    **Range**:
    N/A
  group_subscribed.[N]
    array<string>    **Definition**:
    List of consumer groups that subscribe to the topic.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "group_subscribed": [
    "test-consumer-group"
  ],
  "partitions": [
    {
      "hw": 13598,
      "last_update_timestamp": 1571477180985,
      "leader": 2,
      "leo": 13598,
      "lso": 0,
      "partition": 0,
      "replicas": [
        {
          "broker": 2,
          "in_sync": true,
          "lag": 0,
          "leader": true,
          "size": 123971146
        },
        {
          "broker": 1,
          "in_sync": true,
          "lag": 0,
          "leader": false,
          "size": 123971146
        },
        {
          "broker": 0,
          "in_sync": true,
          "lag": 0,
          "leader": false,
          "size": 123971146
        }
      ]
    },
    {
      "hw": 13601,
      "last_update_timestamp": 1571477077146,
      "leader": 1,
      "leo": 13601,
      "lso": 0,
      "partition": 2,
      "replicas": [
        {
          "broker": 1,
          "in_sync": true,
          "lag": 0,
          "leader": true,
          "size": 123889531
        },
        {
          "broker": 0,
          "in_sync": true,
          "lag": 0,
          "leader": false,
          "size": 123889531
        },
        {
          "broker": 2,
          "in_sync": true,
          "lag": 0,
          "leader": false,
          "size": 123889531
        }
      ]
    },
    {
      "hw": 13599,
      "last_update_timestamp": 1571477172959,
      "leader": 0,
      "leo": 13599,
      "lso": 0,
      "partition": 1,
      "replicas": [
        {
          "broker": 0,
          "in_sync": true,
          "lag": 0,
          "leader": true,
          "size": 127245604
        },
        {
          "broker": 2,
          "in_sync": true,
          "lag": 0,
          "leader": false,
          "size": 127245604
        },
        {
          "broker": 1,
          "in_sync": true,
          "lag": 0,
          "leader": false,
          "size": 127245604
        }
      ]
    }
  ],
  "topic": "test"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
