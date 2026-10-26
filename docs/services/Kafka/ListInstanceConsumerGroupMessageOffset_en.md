# ListInstanceConsumerGroupMessageOffset

This API is used to query the offset of a consumer group.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/groups/{{group}}/message-offset`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine
    required    string    path    Message engine.
  --group
    required    string    path    Consumer group name.
  --instance_id
    required    string    path    Instance ID.
  --topic
    required    string    query    Topic name. Mandatory for querying offset of a consumer group.
  --limit
    optional    string    query    Maximum value.
  --offset
    optional    string    query    Offset.
  --partition
    optional    string    query    Partition name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka ListInstanceConsumerGroupMessageOffset --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka ListInstanceConsumerGroupMessageOffset --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "engine": "value",
    "group": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value",
    "partition": "value",
    "topic": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Kafka ListInstanceConsumerGroupMessageOffset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  group_message_offsets.[N].partition
    integer    Partition.
  group_message_offsets.[N].message_current_offset
    integer    Current offset.
  group_message_offsets.[N].topic
    string    Topic name.
  group_message_offsets.[N].message_log_start_offset
    integer    Start offset.
  group_message_offsets.[N].lag
    integer    Number of remaining messages that can be consumed, that is, the number of accumulated messages.
  group_message_offsets.[N].message_log_end_offset
    integer    End offset.
  group_message_offsets.[N].consumer_id
    string    Consumer ID.
  group_message_offsets.[N].host
    string    Host name.
  group_message_offsets.[N].client_id
    string    Client ID.
  total
    integer    Total.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "group_message_offsets": [
    {
      "client_id": "",
      "consumer_id": "",
      "host": "",
      "lag": 0,
      "message_current_offset": 0,
      "message_log_end_offset": 0,
      "message_log_start_offset": 0,
      "partition": 0,
      "topic": "topic-189717555"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
