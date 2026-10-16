# ListEngineProducts

This API is used to query the product specifications list.

- Service: Kafka (Kafka)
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
    kafka
    **Default Value**:
    N/A
  --product_id
    optional    string    query    **Definition**
    Product ID.
    **Constraints**
    N/A
    **Range**
    [- **s6.2u4g.single.small**: flavor kafka.2u4g.single.small](tag:ax,dt,hws,hws_eu,hws_hk,srg)
    [- **c6.2u4g.single**: flavor kafka.2u4g.single](tag:ax,dt,hws,hws_eu,hws_hk,srg)
    [- **s6.2u4g.cluster.small**: flavor kafka.2u4g.cluster.small](tag:ax,dt,hws,hws_eu,hws_hk,srg)
    - **c6.2u4g.cluster**: flavor kafka.2u4g.cluster
    - **c6.4u8g.cluster**: flavor kafka.4u8g.cluster
    - **c6.8u16g.cluster**: flavor kafka.8u16g.cluster
    - **c6.12u24g.cluster**: flavor kafka.12u24g.cluster
    - **c6.16u32g.cluster**: flavor kafka.16u32g.cluster
    **Default Value**
    N/A
```

## Examples

```bash
hcloud Kafka ListEngineProducts --cli-profile=profileName --engine=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  engine
    string    **Definition**:
    Message engine of DMS.
    **Range**:
    Kafka
  versions.[N]
    array<string>    **Definition**:
    Supported versions.
  products.[N].type
    string    **Definition**
    Product type.
    **Range**
    - **single**: single-node
    - **cluster**: cluster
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
    string    **Definition**:
    Disk I/O code.
    **Range**:
    - **dms.physical.storage.high.v2**: High I/O
    - **dms.physical.storage.ultra.v2**: Ultra-high I/O
    - [**dms.physical.storage.general**: General Purpose SSD](tag:hws,hws_hk,ax,dt)
    - [**dms.physical.storage.extreme**: Extreme SSD](tag:hws,hws_hk,ax,dt)
  products.[N].ios.[N].type
    string    **Definition**:
    Disk type.
    **Range**:
    evs
  products.[N].ios.[N].available_zones.[N]
    array<string>    **Definition**:
    AZ.
  products.[N].ios.[N].unavailable_zones.[N]
    array<string>    **Definition**:
    Unavailable AZs.
  products.[N].support_features.[N].name
    string    **Definition**:
    Feature name.
    **Range**:
    N/A
  products.[N].support_features.[N].properties.max_task
    string    **Definition**:
    Maximum number of Smart Connect tasks.
    **Range**:
    N/A
  products.[N].support_features.[N].properties.min_task
    string    **Definition**:
    Minimum number of Smart Connect tasks.
    **Range**:
    N/A
  products.[N].support_features.[N].properties.max_node
    string    **Definition**:
    Maximum number of Smart Connect nodes.
    **Range**:
    N/A
  products.[N].support_features.[N].properties.min_node
    string    **Definition**:
    Minimum number of Smart Connect nodes.
    **Range**:
    N/A
  products.[N].properties.max_partition_per_broker
    string    **Definition**:
    Maximum number of partitions per broker.
    **Range**:
    N/A
  products.[N].properties.max_broker
    string    **Definition**:
    Maximum number of brokers.
    **Range**:
    N/A
  products.[N].properties.max_storage_per_node
    string    **Definition**:
    Maximum storage per node. Unit: GB.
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
        "max_consumer_per_broker": "string",
        "max_partition_per_broker": "string",
        "max_storage_per_node": "string",
        "max_tps_per_broker": "string",
        "min_broker": "string",
        "min_storage_per_node": "string",
        "product_alias": "string"
      },
      "support_features": [
        {
          "name": "string",
          "properties": {
            "max_node": "string",
            "max_task": "string",
            "min_node": "string",
            "min_task": "string"
          }
        }
      ],
      "type": "string"
    }
  ],
  "versions": [
    "string"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
