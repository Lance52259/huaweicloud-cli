# DeleteBinding

This API is used to delete bindings.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `DELETE /v2/rabbitmq/{{project_id}}/instances/{{instance_id}}/vhosts/{{vhost}}/exchanges/{{exchange}}/destination-type/{{destination_type}}/destination/{{destination}}/properties-key/{{properties_key}}/unbinding`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --destination
    required    string    path    Target binding name.
  --destination_type
    required    string    path    **Definition**
    Type of the binding target.
    **Constraints**
    [N/A](tag:sbc,cmcc,tm,hk_tm,ax,hk_sbc,dt)[The AMQP version only supports queue bindings.](tag:hws,hws_hk,hws_eu)
    **Range**
    - **Exchange**
    - **Queue**
    **Default Value**
    N/A
  --exchange
    required    string    path    Exchange name.
  --instance_id
    required    string    path    Instance ID.
  --properties_key
    required    string    path    URL-translated routing key of the binding. Obtain the routing key from the response of calling the [Querying Bindings of an Exchange](ListBindings.xml) or [Querying Specified Queue Details](ShowQueueDetails.xml) APIs.
  --vhost
    required    string    path    Virtual host name. If the name contains a slash (/), replace it with \_\_F_SLASH__. Otherwise, the calling fails. For example, if the virtual host name is **/test**, the input parameter is **__F_SLASH__test**.
```

## Examples

1. Run `hcloud RabbitMQ DeleteBinding --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RabbitMQ DeleteBinding --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "destination": "value",
    "destination_type": "value",
    "exchange": "value",
    "instance_id": "value",
    "project_id": "value",
    "properties_key": "value",
    "vhost": "value"
  }
}
```

```bash
hcloud RabbitMQ DeleteBinding --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
