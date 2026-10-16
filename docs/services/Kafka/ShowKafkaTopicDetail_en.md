# ShowKafkaTopicDetail

This API is used to obtain Kafka topic details.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/kafka/{{project_id}}/instances/{{instance_id}}/topics-detail/{{topic}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --topic
    required    string    path    **Definition**
    Topic name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud Kafka ShowKafkaTopicDetail --cli-profile=profileName --project_id=value --instance_id=value --topic=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].topic
    string    **Definition**
    Topic name.
    **Range**
    N/A
  [N].create_time
    integer    **Definition**
    Creation time.
    **Range**
    N/A
  [N].partitions.[N].partition
    integer    **Definition**
    Partition ID.
    **Range**
    N/A
  [N].partitions.[N].leader
    integer    **Definition**
    ID of the broker where the leader replica resides.
    **Range**
    N/A
  [N].partitions.[N].replicas.[N]
    array<integer>    **Definition**
    Replica list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "create_time": 1763447003740,
    "partitions": [
      {
        "leader": 2,
        "partition": 0,
        "replicas": [
          2
        ]
      },
      {
        "leader": 0,
        "partition": 1,
        "replicas": [
          0
        ]
      },
      {
        "leader": 1,
        "partition": 2,
        "replicas": [
          1
        ]
      }
    ],
    "topic": "topic-test"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
