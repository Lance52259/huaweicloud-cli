# ShowOneTopic

This API is used to query a topic.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/topics/{{topic}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
    required    string    path    Topic name.
```

## Examples

```bash
hcloud RocketMQ ShowOneTopic --cli-profile=profileName --project_id=value --instance_id=value --topic=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    **Definition**
    Topic name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  total_read_queue_num
    number    **Definition**
    Total number of read queues.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  total_write_queue_num
    number    **Definition**
    Total number of write queues.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  permission
    string    **Definition**
    Permission.
    **Constraints**
    N/A
    **Range**
    - **sub**: subscribe permissions.
    - **pub**: publish permissions.
    - **all**: subscribe and publish permissions.
    **Default Value**
    N/A
  created_at
    integer    **Definition**
    Creation time.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  brokers.[N].broker_name
    string    **Definition**
    Broker name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  brokers.[N].read_queue_num
    number    **Definition**
    Number of read queues.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  brokers.[N].write_queue_num
    number    **Definition**
    Number of write queues.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  message_type
    string    **Definition**
    Message type (available only for RocketMQ 5.x instances).
    **Constraints**
    N/A
    **Range**
    - **NORMAL**: normal messages.
    - **FIFO**: ordered messages.
    - **DELAY**: scheduled messages.
    - **TRANSACTION**: transactional messages.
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
      "read_queue_num": 3,
      "write_queue_num": 3
    }
  ],
  "created_at": 1782377619691,
  "message_type": "NORMAL",
  "name": "topic",
  "permission": "all",
  "total_read_queue_num": 3,
  "total_write_queue_num": 3
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
