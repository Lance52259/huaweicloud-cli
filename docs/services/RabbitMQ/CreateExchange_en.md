# CreateExchange

This API is used to create an exchange.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `PUT /v2/rabbitmq/{{project_id}}/instances/{{instance_id}}/vhosts/{{vhost}}/exchanges`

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
    required    string    body    Exchange name.
  --type
    required    string    body    **Definition**
    x-delayed-type
    **Constraints**
    N/A
    **Range**
    - **direct**: Exchanges route messages to matching queues based on the routing keys.
    - **fanout**: Exchanges route messages to all bound queues.
    - **topic**: Exchanges route messages to queues based on routing key wildcard matching.
    - **headers**: Exchanges are related to the message headers. Routing keys are not used. Exchanges route messages based on matching between key-value pairs in the message headers and the binding (a key-value pair).
    **Default Value**
    N/A
  --arguments
    optional    object    body    Parameter list.
  --durable
    optional    boolean    body    Indicates whether to enable data persistence[ (The AMQP version does not have this parameter because data persistence is enabled by default)](tag:hws,hws_hk,hws_eu).
  --internal
    optional    boolean    body    Internal exchange[ (The AMQP version does not support this parameter)](tag:hws,hws_hk,hws_eu).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RabbitMQ CreateExchange --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RabbitMQ CreateExchange --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "arguments": "value",
    "auto_delete": true,
    "durable": true,
    "internal": true,
    "name": "value",
    "type": "value"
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
hcloud RabbitMQ CreateExchange --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  durable
    boolean    Indicates whether data persistence is enabled.
  default
    boolean    Indicates whether the exchange is default.
  internal
    boolean    Indicates whether the exchange is internal.
  arguments
    object    Parameter list.
  name
    string    Exchange name.
  auto_delete
    boolean    Indicates whether automatic deletion is enabled.
  type
    string    **Definition**
    x-delayed-type
    **Range**
    - **direct**: Exchanges route messages to matching queues based on the routing keys.
    - **fanout**: Exchanges route messages to all bound queues.
    - **topic**: Exchanges route messages to queues based on routing key wildcard matching.
    - **headers**: Exchanges are related to the message headers. Routing keys are not used. Exchanges route messages based on matching between key-value pairs in the message headers and the binding (a key-value pair).
  vhost
    string    Virtual host.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "arguments": {},
  "auto_delete": false,
  "default": false,
  "durable": true,
  "internal": false,
  "name": "exchange_name_demo",
  "type": "direct",
  "vhost": "default"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
