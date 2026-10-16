# CreateBinding

This API is used to add a binding.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `POST /v2/rabbitmq/{{project_id}}/instances/{{instance_id}}/vhosts/{{vhost}}/exchanges/{{exchange}}/binding`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --exchange
    required    string    path    Exchange name.
  --instance_id
    required    string    path    Instance ID.
  --vhost
    required    string    path    Virtual host name. If the name contains a slash (/), replace it with \_\_F_SLASH__. Otherwise, the calling fails. For example, if the virtual host name is **/test**, the input parameter is **__F_SLASH__test**.
  --destination
    required    string    body    Name of a target exchange or queue.
  --destination_type
    required    string    body    **Definition**
    Type of the binding target.
    **Constraints**
    [N/A](tag:sbc,cmcc,tm,hk_tm,ax,hk_sbc)[The AMQP version only supports queue bindings.](tag:hws,hws_hk,hws_eu,srg)
    **Range**
    - **exchange**
    - **queue**
    **Default Value**
    N/A
  --routing_key
    required    string    body    **Definition**
    Binding key-value. This parameter informs the exchange of which queues or exchanges to deliver messages to.
    **Constraints**
    - Cannot contain plus signs (+) or tildes (~).
    - Contains a maximum of 128 characters.
    - Cannot contain Chinese characters.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud RabbitMQ CreateBinding --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RabbitMQ CreateBinding --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "destination": "value",
    "destination_type": "value",
    "routing_key": "value"
  },
  "path": {
    "exchange": "value",
    "instance_id": "value",
    "project_id": "value",
    "vhost": "value"
  }
}
```

```bash
hcloud RabbitMQ CreateBinding --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  source
    string    Binding source.
  destination_type
    string    **Definition**
    Type of the binding target.
    **Range**
    - **exchange**
    - **queue** [AMQP only supports queue bindings.](tag:hws,hws_hk,hws_eu,srg)
  destination
    string    Name of a target exchange or queue.
  routing_key
    string    Binding key-value. This parameter informs the exchange of which queues to deliver messages to.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "destination": "queue_name",
  "destination_type": "queue",
  "routing_key": "binding_key_demo",
  "source": "exchange_name"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
