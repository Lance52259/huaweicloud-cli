# ListTopicPartitions

This API is used to query the partition list of a topic.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/kafka/instances/{{instance_id}}/topics/{{topic}}/partitions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka ListTopicPartitions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka ListTopicPartitions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Kafka ListTopicPartitions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
