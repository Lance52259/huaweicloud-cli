# CreateTopicOrBatchDeleteTopic

This API is used to create a topic or delete topics in batches.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/topics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --action
    optional    string    query    **Definition**
    This parameter is used to delete topics in batches. If it is not set, a topic will be created.
    **Constraints**
    N/A
    **Range**
    - **delete**: batch deletion
    - Left blank: topic creation
    **Default Value**
    N/A
  --brokers.[N]
    optional    array<string>    body    **Definition**
    Associated broker.
    **Constraints**
    This parameter is required only for RocketMQ 4.8.0 instances.
    **Range**
    N/A
    **Default Value**
    N/A
  --message_type
    optional    string    body    Message type (This parameter is mandatory only for RocketMQ 5.x instances).
    Options:
      - **NORMAL** (normal messages)
      - **FIFO** (ordered messages)
      - **DELAY** (scheduled messages)
      - **TRANSACTION** (transactional messages)
  --name
    optional    string    body    **Definition**
    Topic name.
    **Constraints**
    Enter 3 to 64 characters. Use only letters, digits, percent (%), vertical bars (|), hyphens (-), and underscores (_).
    Mandatory for topic creation.
    **Range**
    N/A
    **Default Value**
    N/A
  --permission
    optional    string    body    Permission. This parameter is mandatory only for RocketMQ 4.8.0 instances.
    Options:
      - **pub** (publish)
      - **sub** (subscribe)
      - **all** (publish + subscribe)
  --queue_num
    optional    number    body    Total number of queues. The range is 1–50.
  --queues.[N].broker
    optional    string    body    Associated brokers.
  --queues.[N].queue_num
    optional    number    body    Number of queues. The value ranges from 1 to 50.
  --topics.[N]
    optional    array<string>    body    **Definition**
    Topic list. This parameter is used when topics are deleted in batches.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RocketMQ CreateTopicOrBatchDeleteTopic --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ CreateTopicOrBatchDeleteTopic --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "brokers": [
      {}
    ],
    "message_type": "NORMAL",
    "name": "string",
    "permission": "sub",
    "queue_num": 0,
    "queues": [
      {
        "broker": "string",
        "queue_num": 0
      }
    ],
    "topics": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "action": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RocketMQ CreateTopicOrBatchDeleteTopic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**
    Topic name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  job_id
    string    **Definition**
    ID of the topic deletion task.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "topic-test",
  "job_id": "8abfa7b27fd97930017fd99a8aab0165"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
