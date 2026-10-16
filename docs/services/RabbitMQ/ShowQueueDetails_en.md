# ShowQueueDetails

This API is used to query details of a specified queue.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `GET /v2/rabbitmq/{{project_id}}/instances/{{instance_id}}/vhosts/{{vhost}}/queues/{{queue}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for [querying all instances](ListInstancesDetails.xml) to obtain it. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --queue
    required    string    path    **Definition**:
    Queue name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --vhost
    required    string    path    **Definition**:
    Virtual host name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud RabbitMQ ShowQueueDetails --cli-profile=profileName --project_id=value --instance_id=value --queue=value --vhost=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  vhost
    string    **Definition**:
    Name of the virtual host to which the queue belongs.
    **Range**:
    N/A
  name
    string    **Definition**:
    Queue name.
    **Range**:
    N/A
  durable
    boolean    **Definition**:
    Whether to enable queue persistence.
    **Range**:
    - **true**: Yes
    - **false**: No
  auto_delete
    boolean    **Definition**:
    Whether to enable automatic queue deletion.
    **Range**:
    - **true**: Yes
    - **false**: No
  messages
    integer    **Definition**:
    Accumulated messages.
    **Range**:
    N/A
  consumers
    integer    **Definition**:
    Connected consumers.
    **Range**:
    N/A
  policy
    string    **Definition**
    Policy[ (The AMQP version does not support this parameter)](tag:hws,hws_hk,hws_eu,srg).
    **Range**
    N/A
  arguments.x-message-ttl
    integer    **Definition**:
    Message retention period. This parameter indicates for how long a message in this queue can be retained.
    **Range**:
    N/A
  arguments.x-dead-letter-exchange
    string    **Definition**:
    Name of the dead letter exchange. Rejected and expired messages are re-sent to this exchange.
    **Range**:
    N/A
  arguments.x-dead-letter-routing-key
    string    **Definition**:
    Routing key of the dead letter exchange. The dead letter exchange sends dead letter messages to the queue with a matching routing key.
    **Range**:
    N/A
  arguments.x-queue-mode
    string    **Definition**
    Lazy queue[ (The AMQP version does not have this parameter because all messages are persisted by default)](tag:hws,hws_hk,hws_eu,srg).
    **Range**
    N/A
  consumer_details.[N].consumer_tag
    string    **Definition**:
    Consumer ID.
    **Range**:
    N/A
  consumer_details.[N].channel_details.name
    string    **Definition**:
    Channel details, including the client *IP:Port* and the server *IP:Port* (channel_id).
    **Range**:
    N/A
  consumer_details.[N].channel_details.number
    integer    **Definition**:
    Channel quantity.
    **Range**:
    N/A
  consumer_details.[N].channel_details.user
    string    **Definition**:
    Consumer username. If ACL is enabled, the real username will be returned; otherwise **null** will be returned.
    **Range**:
    N/A
  consumer_details.[N].channel_details.connection_name
    string    **Definition**:
    Connection details, including the client *IP:Port* and the server *IP:Port*.
    **Range**:
    N/A
  consumer_details.[N].channel_details.peer_host
    string    **Definition**:
    IP address of the connected consumer.
    **Range**:
    N/A
  consumer_details.[N].channel_details.peer_port
    integer    **Definition**:
    Port of the process of the connected consumer.
    **Range**:
    N/A
  consumer_details.[N].ack_required
    boolean    **Definition**:
    Whether manual acknowledgement is enabled on the consumer client.
    **Range**:
    - **true**: Yes
    - **false**: No
  consumer_details.[N].prefetch_count
    integer    **Definition**:
    Consumer client preset value.
    **Range**:
    N/A
  queue_bindings.[N].source
    string    **Definition**:
    Exchange name.
    **Range**:
    N/A
  queue_bindings.[N].destination_type
    string    **Definition**
    Type of the binding target.
    **Range**
    - **exchange**
    - **queue**
  queue_bindings.[N].destination
    string    **Definition**
    Binding target.
    **Range**
    N/A
  queue_bindings.[N].routing_key
    string    **Definition**:
    Binding key-value.
    **Range**:
    N/A
  queue_bindings.[N].properties_key
    string    **Definition**:
    URL-translated routing key.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "arguments": {
    "x-dead-letter-exchange": "dead-exchange-deal",
    "x-dead-letter-routing-key": "dead-ex-routing-key",
    "x-message-ttl": 60000,
    "x-queue-mode": "lazy"
  },
  "auto_delete": false,
  "consumer_details": [
    {
      "ack_required": true,
      "channel_details": {
        "connection_name": "connection_name",
        "name": "channel_name",
        "number": 1,
        "peer_host": "192.128.1.254",
        "peer_port": 12345,
        "user": "root"
      },
      "consumer_tag": "tag",
      "prefetch_count": 200
    }
  ],
  "consumers": 10,
  "durable": true,
  "messages": 100,
  "name": "testQueue",
  "policy": "ttl",
  "queue_bindings": [
    {
      "destination": "testQueue",
      "destination_type": "queue",
      "properties_key": "info",
      "routing_key": "info",
      "source": "amq.direct"
    }
  ],
  "vhost": "default"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
