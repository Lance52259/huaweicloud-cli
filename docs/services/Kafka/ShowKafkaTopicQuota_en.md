# ShowKafkaTopicQuota

This API is used to query a topic-level quota task.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/kafka/{{project_id}}/instances/{{instance_id}}/kafka-topic-quota`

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
  --keyword
    optional    string    query    **Definition**:
    Query keyword.
    **Constraints**:
    A query keyword must start with a letter and can only contain letters, hyphens (-), underscores (_), and digits.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --limit
    optional    string    query    **Definition**:
    Number of quotas displayed on each page.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --offset
    optional    string    query    **Definition**:
    Number of pages.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --type
    optional    string    query    **Definition**:
    Query type.
    **Constraints**:
    A query type must start with a letter and can only contain letters, hyphens (-), underscores (_), and digits.
    **Range**:
    The default value is topic.
    **Default Value**:
    topic
```

## Examples

1. Run `hcloud Kafka ShowKafkaTopicQuota --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka ShowKafkaTopicQuota --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "keyword": "value",
    "limit": "value",
    "offset": "value",
    "type": "value"
  }
}
```

```bash
hcloud Kafka ShowKafkaTopicQuota --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.[N].topic
    string    Topic name.
  quotas.[N].producer_byte_rate
    integer    Producer rate.
  quotas.[N].consumer_byte_rate
    integer    Consumer rate.
  count
    integer    Number of topic quotas.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "quotas": [
    {
      "consumer-byte-rate": 2048,
      "producer-byte-rate": 1024,
      "topic": "topic-001"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
