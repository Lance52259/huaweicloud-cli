# CreateQueue

This API is used to create a queue.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `PUT /v2/rabbitmq/{{project_id}}/instances/{{instance_id}}/vhosts/{{vhost}}/queues`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --vhost
    required    string    path    Virtual host name. If the name contains a slash (/), replace it with \_\_F_SLASH__. Otherwise, the calling fails. For example, if the virtual host name is **/test**, the input parameter is **__F_SLASH__test**.
  --auto_delete
    required    boolean    body    Indicates whether to enable automatic deletion.
  --name
    required    string    body    Queue name.
  --dead_letter_exchange
    optional    string    body    Name of the dead letter exchange. Rejected and expired messages are re-sent to this exchange.
  --dead_letter_routing_key
    optional    string    body    Routing key of the dead letter exchange. The dead letter exchange sends dead letter messages to the queue with a matching routing key.
  --durable
    optional    boolean    body    Indicates whether to enable data persistence[ (The AMQP version does not have this field because data persistence is enabled by default)](tag:hws,hws_hk,hws_eu,srg).
  --lazy_mode
    optional    string    body    To make this queue lazy, enter **lazy**. Lazy queues store more messages on disk and save memory. If this parameter is not set, messages are stored in memory and delivered quickly. [(AMQP stores messages to disks by default. This field is not involved.)](tag:hws,hws_hk,hws_eu,srg)
  --message_ttl
    optional    integer    body    Indicates for how long a message in this queue can be retained.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RabbitMQ CreateQueue --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RabbitMQ CreateQueue --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auto_delete": true,
    "dead_letter_exchange": "string",
    "dead_letter_routing_key": "string",
    "durable": true,
    "lazy_mode": "string",
    "message_ttl": 0,
    "name": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "vhost": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RabbitMQ CreateQueue --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    Queue name.
  auto_delete
    boolean    Indicates whether to enable automatic deletion.
  durable
    boolean    Indicates whether to enable data persistence[ (The AMQP version does not have this field because data persistence is enabled by default)](tag:hws,hws_hk,hws_eu,srg).
  dead_letter_exchange
    string    Name of the dead letter exchange. Rejected and expired messages are re-sent to this exchange.
  dead_letter_routing_key
    string    Routing key of the dead letter exchange. The dead letter exchange sends dead letter messages to the queue with a matching routing key.
  message_ttl
    integer    Indicates for how long a message in this queue can be retained.
  lazy_mode
    string    To make this queue lazy, enter **lazy**. Lazy queues store more messages on disk and save memory. If this parameter is not set, messages are stored in memory and delivered quickly. [(AMQP stores messages to disks by default. This field is not involved.)](tag:hws,hws_hk,hws_eu,srg)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "auto_delete": true,
  "dead_letter_exchange": "string",
  "dead_letter_routing_key": "string",
  "durable": true,
  "lazy_mode": "lazy",
  "message_ttl": 60000,
  "name": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
