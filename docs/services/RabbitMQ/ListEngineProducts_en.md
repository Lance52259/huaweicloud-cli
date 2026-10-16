# ListEngineProducts

This API is used to query the product specifications.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `GET /v2/{{engine}}/products`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --engine
    required    string    path    **Definition**:
    Engine type.
    **Constraints**:
    N/A
    **Range**:
    **rabbitmq**: RabbitMQ engine.
    **Default Value**:
    N/A
  --product_id
    optional    string    query    **Definition**
    Product ID.
    **Constraints**
    N/A
    **Range**
    - **c6.2u4g.single**: flavor rabbitmq.2u4g.single
    - **c6.4u8g.single**: flavor rabbitmq.4u8g.single
    - **c6.8u16g.single**: flavor rabbitmq.8u16g.single
    - **c6.16u32g.single**: flavor rabbitmq.16u32g.single
    - **c6.24u48g.single**: flavor rabbitmq.24u48g.single
    - **c6.2u4g.cluster**: flavor rabbitmq.2u4g.cluster
    - **c6.4u8g.cluster**: flavor rabbitmq.4u8g.cluster
    - **c6.8u16g.cluster**: flavor rabbitmq.8u16g.cluster
    - **c6.12u24g.cluster**: flavor rabbitmq.12u24g.cluster
    - **c6.16u32g.cluster**: flavor rabbitmq.16u32g.cluster
    - **c6.24u48g.cluster**: flavor rabbitmq.24u48g.cluster
    - **c6.32u64g.cluster**: flavor rabbitmq.32u64g.cluster
    **Default Value**
    N/A
```

## Examples

```bash
hcloud RabbitMQ ListEngineProducts --cli-profile=profileName --engine=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  engine
    string    **Definition**:
    Engine type.
    **Range**:
    **rabbitmq**: RabbitMQ engine.
  total
    integer    **Definition**
    Total number of query results.
    **Range**
    N/A
  next_offset
    integer    **Definition**
    Next offset.
    **Range**
    N/A
  previous_offset
    integer    **Definition**
    Previous offset.
    **Range**
    N/A
  versions.[N]
    array<string>    **Definition**:
    Supported versions.
  products.[N].type
    string    **Definition**
    Product type.
    **Range**
    - **single**: single-node
    - **cluster**: cluster
    [- **single.professional**: single-node professional edition, AMQP product type.](tag:hws,hws_hk,hws_eu,srg)
    [- **cluster.professional**: cluster professional edition, AMQP product type.](tag:hws,hws_hk,hws_eu,srg)
  products.[N].product_id
    string    **Definition**:
    Product ID.
    **Range**:
    N/A
  products.[N].ecs_flavor_id
    string    **Definition**:
    ECS flavor.
    **Range**:
    N/A
  products.[N].billing_code
    string    **Definition**:
    Billing mode.
    **Range**:
    N/A
  products.[N].arch_types.[N]
    array<string>    **Definition**:
    CPU architecture.
  products.[N].charging_mode.[N]
    array<string>    **Definition**:
    Billing mode.
  products.[N].ios.[N].io_spec
    string    **Definition**
    Storage flavor code.
    **Range**
    - **dms.physical.storage.high.v2**: high I/O disk
    - **dms.physical.storage.ultra.v2**: ultra-high I/O disk
    [- **dms.physical.storage.general**: general-purpose SSD](tag:hws,hws_hk,ax,dt)
    [- **dms.physical.storage.extreme**: extreme SSD](tag:hws,hws_hk,ax,dt)
  products.[N].ios.[N].type
    string    **Definition**
    Service type.
    **Range**
    evs
  products.[N].ios.[N].available_zones.[N]
    array<string>    **Definition**:
    AZ.
  products.[N].ios.[N].unavailable_zones.[N]
    array<string>    **Definition**:
    Unavailable AZs.
  products.[N].support_features.[N]
    array<object>    **Definition**:
    List of features supported by instances of the current specifications.
  products.[N].properties.step_length
    string    **Definition**:
    Node quantity increase step.
    **Range**:
    N/A
  products.[N].properties.max_queue_per_broker
    string    **Definition**:
    Maximum number of queues per broker.
    **Range**:
    N/A
  products.[N].properties.max_connection_per_broker
    string    **Definition**:
    Maximum number of connections per broker.
    **Range**:
    N/A
  products.[N].properties.max_broker
    string    **Definition**:
    Maximum number of brokers.
    **Range**:
    N/A
  products.[N].properties.max_storage_per_node
    string    **Definition**:
    Maximum storage space of each broker. Unit: GB.
    **Range**:
    N/A
  products.[N].properties.max_consumer_per_broker
    string    **Definition**:
    Maximum number of consumers of each broker.
    **Range**:
    N/A
  products.[N].properties.min_broker
    string    **Definition**:
    Minimum number of brokers.
    **Range**:
    N/A
  products.[N].properties.max_bandwidth_per_broker
    string    **Definition**:
    Maximum bandwidth of each broker.
    **Range**:
    N/A
  products.[N].properties.min_storage_per_node
    string    **Definition**:
    Minimum storage per node. Unit: GB.
    **Range**:
    N/A
  products.[N].properties.max_tps_per_broker
    string    **Definition**:
    Maximum TPS of each broker.
    **Range**:
    N/A
  products.[N].properties.engine_versions
    string    **Definition**
    Message engine version.
    **Range**
    N/A
  products.[N].properties.product_alias
    string    **Definition**:
    Alias of **product_id**.
    **Range**:
    N/A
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
        "engine_versions": "string",
        "max_bandwidth_per_broker": "string",
        "max_broker": "string",
        "max_connection_per_broker": "string",
        "max_consumer_per_broker": "string",
        "max_queue_per_broker": "string",
        "max_storage_per_node": "string",
        "max_tps_per_broker": "string",
        "min_broker": "string",
        "min_storage_per_node": "string",
        "product_alias": "string",
        "step_length": "string"
      },
      "support_features": [
        {}
      ],
      "type": "string"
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
