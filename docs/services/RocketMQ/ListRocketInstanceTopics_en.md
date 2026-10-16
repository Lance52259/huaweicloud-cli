# ListRocketInstanceTopics

This API is used to query the topic list of a RocketMQ instance.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/topics`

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
  --limit
    optional    integer    query    **Definition**
    Number of records to query.
    **Constraints**
    N/A
    **Range**
    1–50
    **Default value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Offset where the query starts.
    **Constraints**
    N/A
    **Range**
    ≥ 0
    **Default value**
    N/A
```

## Examples

```bash
hcloud RocketMQ ListRocketInstanceTopics --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Definition**
    Total number of topics.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  max
    integer    **Definition**
    Maximum number of topics that can be created.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  remaining
    integer    **Definition**
    Remaining number of topics that can be created.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  next_offset
    integer    **Definition**
    Offset of the next page.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  previous_offset
    integer    **Definition**
    Offset of the previous page.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  topics.[N].name
    string    **Definition**
    Topic name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  topics.[N].total_read_queue_num
    number    **Definition**
    Total number of read queues.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  topics.[N].total_write_queue_num
    number    **Definition**
    Total number of write queues.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  topics.[N].permission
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
  topics.[N].created_at
    integer    **Definition**
    Creation time.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  topics.[N].brokers.[N].broker_name
    string    **Definition**
    Broker name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  topics.[N].brokers.[N].read_queue_num
    number    **Definition**
    Number of read queues.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  topics.[N].brokers.[N].write_queue_num
    number    **Definition**
    Number of write queues.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  topics.[N].message_type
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
  "max": 0,
  "next_offset": 0,
  "previous_offset": 0,
  "remaining": 0,
  "topics": [
    {
      "brokers": [
        {
          "broker_name": "string",
          "read_queue_num": 0,
          "write_queue_num": 0
        }
      ],
      "created_at": 0,
      "message_type": "NORMAL",
      "name": "string",
      "permission": "sub",
      "total_read_queue_num": 0,
      "total_write_queue_num": 0
    }
  ],
  "total": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
