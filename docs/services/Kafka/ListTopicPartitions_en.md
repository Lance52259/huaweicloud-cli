# ListTopicPartitions

This API is used to query the partition list of a topic.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/kafka/instances/{{instance_id}}/topics/{{topic}}/partitions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --topic
    required    string    path    Topic.
  --limit
    optional    integer    query    Maximum number of records that can be returned.
  --offset
    optional    integer    query    Offset. The records after this offset will be queried.
```

## Examples

1. Run `hcloud Kafka ListTopicPartitions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka ListTopicPartitions --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "topic": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud Kafka ListTopicPartitions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total records.
  partitions.[N].partition
    integer    Partition ID.
  partitions.[N].start_offset
    integer    Start offset.
  partitions.[N].last_offset
    integer    Last offset.
  partitions.[N].message_count
    integer    Number of messages in a partition.
  partitions.[N].last_update_time
    integer    Last update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "partitions": [
    {
      "last_offset": 1216303,
      "last_update_time": 1688011291458,
      "message_count": 1216303,
      "partition": 0,
      "start_offset": 0
    },
    {
      "last_offset": 985447,
      "last_update_time": 1688011291469,
      "message_count": 985447,
      "partition": 1,
      "start_offset": 0
    },
    {
      "last_offset": 923340,
      "last_update_time": 1688011291526,
      "message_count": 923340,
      "partition": 2,
      "start_offset": 0
    }
  ],
  "total": 3
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
