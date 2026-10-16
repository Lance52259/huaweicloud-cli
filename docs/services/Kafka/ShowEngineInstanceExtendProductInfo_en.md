# ShowEngineInstanceExtendProductInfo

This API is used to query the product information for instance specification modification.

- Service: Kafka (Kafka)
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
    required    string    path    Message engine.
  --instance_id
    required    string    path    Instance ID.
  --type
    required    string    query    Product edition.
    - **advanced**: premium edition
```

## Examples

```bash
hcloud Kafka ShowEngineInstanceExtendProductInfo --cli-profile=profileName --project_id=value --engine=value --instance_id=value --type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  engine
    string    Message engine type: kafka.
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
  products.[N].ecs_flavor_id
    string    ECS flavor used by the product.
  products.[N].arch_types.[N]
    array<string>    Supported CPU architectures.
  products.[N].charging_mode.[N]
    array<string>    Supported billing modes.
  products.[N].ios.[N].io_spec
    string    **Definition**
    Storage I/O specification.
    **Range**
    - **dms.physical.storage.high.v2**: high I/O EVS
    - **dms.physical.storage.ultra.v2**: ultra-high I/O EVS
    - [**dms.physical.storage.general**: general-purpose SSD EVS](tag:hws,hws_hk,dt,ax)
    - [**dms.physical.storage.extreme**: extreme SSD EVS](tag:hws,hws_hk,dt,ax)
  products.[N].ios.[N].available_zones.[N]
    array<string>    AZs where there are available resources.
  products.[N].ios.[N].type
    string    **Definition**
    I/O type.
    **Range**
    evs
  products.[N].ios.[N].unavailable_zones.[N]
    array<string>    AZs where resources are sold out.
  products.[N].support_features.[N].name
    string    Feature name.
  products.[N].support_features.[N].properties.{*}
    string    Key-value pair of a feature.
  products.[N].properties.max_partition_per_broker
    string    Maximum number of partitions of each broker.
  products.[N].properties.max_broker
    string    Maximum number of brokers.
  products.[N].properties.max_storage_per_node
    string    Maximum storage space of each broker. Unit: GB.
  products.[N].properties.max_consumer_per_broker
    string    Maximum number of consumers of each broker.
  products.[N].properties.min_broker
    string    Minimum number of brokers.
  products.[N].properties.max_bandwidth_per_broker
    string    Maximum bandwidth of each broker.
  products.[N].properties.min_storage_per_node
    string    Minimum storage space of each broker. Unit: GB.
  products.[N].properties.max_tps_per_broker
    string    Maximum TPS of each broker.
  products.[N].properties.product_alias
    string    Alias of **product_id**.
  products.[N].available_zones.[N]
    array<string>    AZs where there are available resources.
  products.[N].unavailable_zones.[N]
    array<string>    AZs where resources are sold out.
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
      "available_zones": [
        "string"
      ],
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
  "versions": [
    "string"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
