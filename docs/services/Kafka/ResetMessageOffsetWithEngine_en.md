# ResetMessageOffsetWithEngine

Kafka instances do not support resetting the consumer offset online. Before resetting, stop the client for which the offset is to be reset. After a client is stopped, the server considers the client offline only after the time period specified in **ConsumerConfig.SESSION_TIMEOUT_MS_CONFIG** (1000 ms by default).

- Service: Kafka (Kafka)
- API Version: v2
- Request: `PUT /v2/kafka/{{project_id}}/instances/{{instance_id}}/groups/{{group}}/reset-message-offset`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud Kafka ResetMessageOffsetWithEngine --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka ResetMessageOffsetWithEngine --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "message_offset": 1,
    "partition": 1,
    "timestamp": 1,
    "topic": "value"
  },
  "path": {
    "group": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Kafka ResetMessageOffsetWithEngine --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
