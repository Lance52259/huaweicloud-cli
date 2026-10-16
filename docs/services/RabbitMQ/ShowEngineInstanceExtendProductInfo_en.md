# ShowEngineInstanceExtendProductInfo

This API is used to query the product information for specification modification of instances with new flavors.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `GET /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/extend`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine
    required    string    path    Message engine, which is **rabbitmq**.
  --instance_id
    required    string    path    Instance ID.
  --type
    optional    string    query    **Definition**
    Product type.
    **Constraints**
    N/A
    **Range**
    **advanced**: premium edition
    **Default Value**
    N/A
```

## Examples

```bash
hcloud RabbitMQ ShowEngineInstanceExtendProductInfo --cli-profile=profileName --project_id=value --engine=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of query results.
  next_offset
    integer    Next offset.
  previous_offset
    integer    Previous offset.
  engine
    string    Message engine.
  versions.[N]
    array<string>    Versions supported by the message engine.
  products.[N].type
    string    **Definition**
    Instance type.
    **Range**
    - **single**: single-node
    - **cluster**: cluster
  products.[N].product_id
    string    Product ID.
  products.[N].billing_code
    string    Billing mode.
  products.[N].ecs_flavor_id
    string    ECS flavor used by the product.
  products.[N].arch_types.[N]
    array<string>    Supported CPU architectures.
  products.[N].charging_mode.[N]
    array<string>    Supported billing modes.
  products.[N].ios.[N].io_spec
    string    **Definition**
    Storage I/O flavor.
    **Range**
    - **dms.physical.storage.high.v2**: high I/O EVS
    - **dms.physical.storage.ultra.v2**: ultra-high I/O EVS
    [- **dms.physical.storage.general**: general-purpose SSD EVS](tag:hws,hws_hk,ax,dt)
    [- **dms.physical.storage.extreme**: extreme SSD EVS](tag:hws,hws_hk,ax,dt)
  products.[N].ios.[N].available_zones.[N]
    array<string>    AZs where there are available resources.
  products.[N].ios.[N].type
    string    **Definition**
    I/O type.
    **Range**
    evs
  products.[N].ios.[N].unavailable_zones.[N]
    array<string>    AZs where resources are sold out.
  products.[N].properties.max_broker
    string    Maximum number of brokers.
  products.[N].properties.max_storage_per_node
    string    Maximum storage space of each broker. Unit: GB.
  products.[N].properties.min_broker
    string    Minimum number of brokers.
  products.[N].properties.min_storage_per_node
    string    Minimum storage space of each broker. Unit: GB.
  products.[N].properties.max_connection_per_broker
    string    Maximum number of connections.
  products.[N].properties.step_length
    string    Increment.
  products.[N].properties.product_alias
    string    Alias of **product_id**.
  products.[N].properties.max_queue_per_broker
    string    Maximum number of queues.
  products.[N].available_zones.[N]
    array<string>    AZs where there are available resources.
  products.[N].unavailable_zones.[N]
    array<string>    AZs where resources are sold out.
  products.[N].support_features.[N].name
    string    Feature name.
  products.[N].support_features.[N].properties.{*}
    string    Key-value pair of a feature.
  products.[N].qingtian_incompatible
    boolean    Whether Qingtian is compatible.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "engine": "string",
  "next_offset": 0,
  "previous_offset": 0,
  "products": [
    {
      "arch_types": [
        "string"
      ],
      "available_zones": [
        "string"
      ],
      "billing_code": "string",
      "charging_mode": [
        "string"
      ],
      "ecs_flavor_id": "string",
      "ios": [
        {
          "available_zones": [
            "string"
          ],
          "io_spec": "string",
          "type": "string",
          "unavailable_zones": [
            "string"
          ]
        }
      ],
      "product_id": "string",
      "properties": {
        "max_broker": "string",
        "max_connection_per_broker": "string",
        "max_queue_per_broker": "string",
        "max_storage_per_node": "string",
        "min_broker": "string",
        "min_storage_per_node": "string",
        "product_alias": "string",
        "step_length": "string"
      },
      "qingtian_incompatible": true,
      "support_features": [
        {
          "name": "string",
          "properties": {
            "{*}": "string"
          }
        }
      ],
      "type": "string",
      "unavailable_zones": [
        "string"
      ]
    }
  ],
  "total": 0,
  "versions": [
    "string"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
