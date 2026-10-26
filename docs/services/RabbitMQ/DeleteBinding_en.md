# DeleteBinding

This API is used to delete bindings.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `DELETE /v2/rabbitmq/{{project_id}}/instances/{{instance_id}}/vhosts/{{vhost}}/exchanges/{{exchange}}/destination-type/{{destination_type}}/destination/{{destination}}/properties-key/{{properties_key}}/unbinding`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RabbitMQ DeleteBinding --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RabbitMQ DeleteBinding --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RabbitMQ DeleteBinding --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
