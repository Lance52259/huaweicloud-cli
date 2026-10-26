# ShowConsumerListOrDetails

This API is used to query the consumer group list or details.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/groups/{{group}}/topics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group
    required    string    path    **Definition**
    Consumer group name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default value**
    N/A
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Maximum number of topics that can be returned in a query.
    **Constraints**
    N/A
    **Range**
    1–50
    **Default value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset where the query starts.
    **Constraints**
    N/A
    **Range**
    ≥ 0
    **Default value**
    0
  --topic
    optional    string    query    **Definition**
    Topic to be queried. If this parameter is not specified, the entire topic list is queried. If this parameter is specified, details of the topic are queried.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RocketMQ ShowConsumerListOrDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ ShowConsumerListOrDetails --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "group": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "topic": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RocketMQ ShowConsumerListOrDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  topics.[N]
    array<string>    **Definition**
    Topic list. This parameter is displayed only when you query the topic consumption list.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  total
    integer    **Definition**
    Total number of topics. This parameter is displayed only when you query the topic consumption list.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  lag
    integer    **Definition**
    Total number of accumulated messages.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  max_offset
    integer    **Definition**
    Total number of messages.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  consumer_offset
    integer    **Definition**
    Number of consumed messages.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  brokers.[N].broker_name
    string    **Definition**
    Names of the associated brokers.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  brokers.[N].queues.[N].id
    integer    **Definition**
    Queue ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  brokers.[N].queues.[N].lag
    integer    **Definition**
    Total number of accumulated messages in the queue.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  brokers.[N].queues.[N].broker_offset
    integer    **Definition**
    Total number of messages in the queue.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  brokers.[N].queues.[N].consumer_offset
    integer    **Definition**
    Number of consumed messages.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  brokers.[N].queues.[N].last_message_time
    integer    **Definition**
    Time (UNIX, in millisecond) when the latest consumed message was stored.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  brokers.[N].queues.[N].client_id
    string    **Definition**
    Client ID.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "brokers": [
    {
      "broker_name": "string",
      "queues": [
        {
          "broker_offset": 0,
          "client_id": "string",
          "consumer_offset": 0,
          "id": 0,
          "lag": 0,
          "last_message_time": 1679398537088
        }
      ]
    }
  ],
  "consumer_offset": 0,
  "lag": 0,
  "max_offset": 0,
  "topics": [
    "topic01",
    "topic02"
  ],
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
