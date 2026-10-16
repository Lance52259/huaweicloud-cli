# ShowTopicStatus

This API is used to query the number of messages in a topic.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/topics/{{topic}}/status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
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
```

## Examples

```bash
hcloud RocketMQ ShowTopicStatus --cli-profile=profileName --project_id=value --instance_id=value --topic=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  max_offset
    integer    **Definition**
    Maximum offset.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  min_offset
    integer    **Definition**
    Minimum offset.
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
  brokers.[N].queues.[N].min_offset
    integer    **Definition**
    Minimum offset.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  brokers.[N].queues.[N].max_offset
    integer    **Definition**
    Maximum offset.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  brokers.[N].queues.[N].last_message_time
    integer    **Definition**
    Time of the last message.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  brokers.[N].broker_name
    string    **Definition**
    Node name.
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
  "brokers": [
    {
      "broker_name": "broker-0",
      "queues": [
        {
          "id": 0,
          "last_message_time": 1634710330362,
          "max_offset": 15,
          "min_offset": 0
        },
        {
          "id": 1,
          "last_message_time": 1634710330496,
          "max_offset": 20,
          "min_offset": 0
        }
      ]
    },
    {
      "broker_name": "broker-1",
      "queues": [
        {
          "id": 0,
          "last_message_time": 1634710330451,
          "max_offset": 15,
          "min_offset": 0
        }
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
