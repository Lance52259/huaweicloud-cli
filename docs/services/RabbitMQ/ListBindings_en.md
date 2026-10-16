# ListBindings

This API is used to query bindings of an exchange.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `GET /v2/rabbitmq/{{project_id}}/instances/{{instance_id}}/vhosts/{{vhost}}/exchanges/{{exchange}}/binding`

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
```

## Examples

```bash
hcloud RabbitMQ ListBindings --cli-profile=profileName --project_id=value --exchange=value --instance_id=value --vhost=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Number of displayed records.
  total
    integer    Total number of results in a query.
  items.[N].source
    string    **Definition**:
    Exchange name.
    **Range**:
    N/A
  items.[N].destination_type
    string    **Definition**
    Type of the binding target.
    **Range**
    - **exchange**
    - **queue**
  items.[N].destination
    string    **Definition**
    Binding target.
    **Range**
    N/A
  items.[N].routing_key
    string    **Definition**:
    Binding key-value.
    **Range**:
    N/A
  items.[N].properties_key
    string    **Definition**:
    URL-translated routing key.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "destination": "queue-test",
      "destination_type": "queue",
      "properties_key": "test-routing-key",
      "routing_key": "test-routing-key",
      "source": "exchange-test"
    }
  ],
  "size": 1,
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
