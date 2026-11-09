# ResetMessageOffsetWithEngine

Kafka instances do not support resetting the consumer offset online. Before resetting, stop the client for which the offset is to be reset. After a client is stopped, the server considers the client offline only after the time period specified in **ConsumerConfig.SESSION_TIMEOUT_MS_CONFIG** (1000 ms by default).

- Service: Kafka (Kafka)
- API Version: v2
- Request: `PUT /v2/kafka/{{project_id}}/instances/{{instance_id}}/groups/{{group}}/reset-message-offset`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group
    required    string    path    Consumer group name.
  --instance_id
    required    string    path    Instance ID.
  --partition
    required    integer    body    Partition number. The default value is **-1**, indicating that all partitions are reset.
  --topic
    required    string    body    Topic name.
  --message_offset
    optional    integer    body    Resetting consumer group offset to the specified position.
    - If this position is earlier than the current earliest offset, the offset will be reset to the earliest offset.
    - If this offset is later than the current largest offset, the offset will be reset to the latest offset.
    
    **Either **message_offset** or **timestamp** must be specified.**
  --timestamp
    optional    integer    body    Specified time that the offset is to be reset to. The value is a Unix timestamp, in millisecond.
    - If this time is earlier than the current earliest timestamp, the offset will be reset to the earliest timestamp.
    - If this time is later than the current largest timestamp, the offset will be reset to the latest timestamp.
    
    **Either **message_offset** or **timestamp** must be specified.**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka ResetMessageOffsetWithEngine --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka ResetMessageOffsetWithEngine --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "message_offset": 0,
    "partition": 0,
    "timestamp": 0,
    "topic": "string"
  },
  "path": {
    "group": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Kafka ResetMessageOffsetWithEngine --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
