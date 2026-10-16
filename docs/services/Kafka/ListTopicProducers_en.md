# ListTopicProducers

This API is used to query the current producer list of a topic.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/kafka/instances/{{instance_id}}/topics/{{topic}}/producers`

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
    Topic.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Maximum number of records that can be returned.
    **Constraints**:
    N/A
    **Range**:
    1–50
    **Default Value**:
    N/A
  --offset
    optional    integer    query    **Definition**:
    Offset. The records after this offset will be queried.
    **Constraints**:
    N/A
    **Range**:
    ≥ 0
    **Default Value**:
    N/A
```

## Examples

1. Run `hcloud Kafka ListTopicProducers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka ListTopicProducers --skeleton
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
hcloud Kafka ListTopicProducers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Definition**:
    Total number of records.
    **Range**:
    0–10,000
  producers.[N].producer_address
    string    **Definition**:
    Producer address.
    **Range**:
    N/A
  producers.[N].broker_address
    string    **Definition**:
    Broker address.
    **Range**:
    N/A
  producers.[N].join_time
    integer    **Definition**:
    Join time, which is a Unix timestamp.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "producers": [
    {
      "broker_address": "192.0.0.146:9092",
      "join_time": 1687204743328,
      "producer_address": "192.0.0.149:40443"
    },
    {
      "broker_address": "192.0.0.80:9092",
      "join_time": 1687204745939,
      "producer_address": "192.0.0.149:13807"
    },
    {
      "broker_address": "192.0.0.71:9092",
      "join_time": 1687204744934,
      "producer_address": "192.0.0.149:31876"
    }
  ],
  "total": 3
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
