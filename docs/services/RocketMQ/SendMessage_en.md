# SendMessage

This API is used to send a message.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `POST /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/messages`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine
    required    string    path    **Definition**
    Engine.
    **Constraints**
    N/A
    **Range**
    - **rocketmq**: RocketMQ message engine.
    - **reliability**: RocketMQ message engine alias.
    **Default Value**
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
  --body
    required    string    body    **Definition**
    Message content.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --topic
    required    string    body    **Definition**
    Topic name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --property_list.[N].name
    optional    string    body    **Definition**
    Feature name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --property_list.[N].value
    optional    string    body    **Definition**
    Feature value.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RocketMQ SendMessage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ SendMessage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "body": "string",
    "property_list": [
      {
        "name": "string",
        "value": "string"
      }
    ],
    "topic": "string"
  },
  "path": {
    "engine": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RocketMQ SendMessage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  topic
    string    **Definition**
    Topic name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  body
    string    **Definition**
    Message content.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  property_list.[N].name
    string    **Definition**
    Feature name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  property_list.[N].value
    string    **Definition**
    Feature value.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  msg_id
    string    **Definition**
    Message ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  queue_id
    number    **Definition**
    Queue ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  queue_offset
    number    **Definition**
    Queue offset.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  broker_name
    string    **Definition**
    Broker name.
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
  "body": "test",
  "broker_name": "broker-0",
  "msg_id": "644F0E2A315323EAB33D8F4733110009",
  "property_list": [],
  "queue_id": 0,
  "queue_offset": 0,
  "topic": "aaaaaaaaaaaa"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
