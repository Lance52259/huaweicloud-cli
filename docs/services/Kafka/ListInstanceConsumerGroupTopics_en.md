# ListInstanceConsumerGroupTopics

This API is used to query topics of a specified consumer group.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/groups/{{group}}/topics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine
    required    string    path    Engine.
  --group
    required    string    path    Consumer group ID.
  --instance_id
    required    string    path    Instance ID.
  --limit
    optional    integer    query    Maximum number of topics returned in the current query. The default value is **10**. The range is 1 to 50.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be no less than 0.
  --sort_dir
    optional    string    query    Sort in:
    - **asc**: ascending order
    - **desc** (default): descending order
  --sort_key
    optional    string    query    Sorting rule:
    - **topic**: topic name
    - **partition**: number of partitions
    - **messages** (default): number of messages
  --topic
    optional    string    query    Topic name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka ListInstanceConsumerGroupTopics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka ListInstanceConsumerGroupTopics --skeleton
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
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "topic": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Kafka ListInstanceConsumerGroupTopics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  topics.[N].topic
    string    Topic name
  topics.[N].partitions
    integer    Partition.
  topics.[N].lag
    integer    Number of stacked messages.
  total
    integer    Total.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "topics": [
    {
      "lag": 0,
      "partitions": 1,
      "topic": "topic-1"
    },
    {
      "lag": 10,
      "partitions": 2,
      "topic": "topic-2"
    }
  ],
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
