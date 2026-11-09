# UpdateTopic

This API is used to modify a topic.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instances/{{instance_id}}/topics/{{topic}}`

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
  --topic
    required    string    path    **Definition**
    Topic name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --permission
    optional    string    body    **Definition**
    Permission.
    **Constraints**
    This parameter can be modified only for v4.8.0 instances.
    **Range**
    N/A
    **Default Value**
    N/A
  --queues.[N].broker
    optional    string    body    **Definition**:
    Broker name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --queues.[N].read_queue_num
    optional    number    body    **Definition**:
    Number of read queues.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --queues.[N].write_queue_num
    optional    number    body    **Definition**:
    Number of write queues.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --read_queue_num
    optional    number    body    **Definition**
    Total number of read queues.
    **Constraints**
    This parameter can be modified only for v4.8.0 instances.
    **Range**
    N/A
    **Default Value**
    N/A
  --topic_desc
    optional    string    body    **Definition**:
    Topic description.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --write_queue_num
    optional    number    body    **Definition**
    Total number of write queues.
    **Constraints**
    This parameter can be modified only for v4.8.0 instances.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RocketMQ UpdateTopic --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ UpdateTopic --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "permission": "sub",
    "queues": [
      {
        "broker": "string",
        "read_queue_num": 0,
        "write_queue_num": 0
      }
    ],
    "read_queue_num": 0,
    "topic_desc": "string",
    "write_queue_num": 0
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "topic": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RocketMQ UpdateTopic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
