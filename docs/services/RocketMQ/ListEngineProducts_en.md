# ListEngineProducts

This API is used to query the flavor list of an engine.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/{{engine}}/products`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --engine
    required    string    path    **Definition**
    Message engine type.
    **Constraints**
    N/A
    **Range**
    - **rocketmq**: RocketMQ message engine.
    - **reliability**: RocketMQ message engine alias.
    **Default Value**
    rocketmq
  --limit
    optional    integer    query    **Definition**
    Number of records to query.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset where the query starts.
    **Constraints**
    N/A
    **Range**
    ≥ 0
    **Default Value**
    0
  --product_id
    optional    string    query    **Definition**
    RocketMQ instance flavors. [For x86-based flavors, the suffix is .x86; for Arm-based flavors, the suffix is .arm. **single**: single-node; **cluster**: cluster.](tag:hcs,fcs,hcs_oemout)
    
    **Constraints**
    N/A
    
    **Range**
    [If **type** is **single.basic**, select single-node flavors. If **type** is **cluster.basic**, select cluster flavors.](tag:dt)
    [- **c6.2u8g.cluster.x86** or **c6.2u8g.cluster.arm**: Max. 50 partitions and 100 consumer groups per broker](tag:fcs)
    [- **c6.4u8g.cluster.small**: Max. 2,000 topics and 2,000 consumer groups per broker](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- **c6.4u8g.cluster**: Max. 4,000 topics and 4,000 consumer groups per broker](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- **c6.4u16g.cluster.x86** or **c6.4u16g.cluster.arm**: Max. 100 partitions and 200 consumer groups per broker](tag:hcs,hcs_oemout)
    [- **c6.8u16g.cluster**: Max. 8,000 topics and 8,000 consumer groups per broker](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- **c6.8u32g.cluster.x86** or **c6.8u32g.cluster.arm**: Max. 200 topics and 400 consumer groups per broker](tag:hcs,fcs,hcs_oemout)
    [- **c6.12u24g.cluster**: Max. 12,000 topics and 12,000 consumer groups per broker](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- **c6.16u64g.cluster.x86** or **c6.16u64g.cluster.arm**: Max. 300 topics and 600 consumer groups per broker](tag:hcs,fcs,hcs_oemout)
    [- **c6.16u32g.cluster**: Max. 16,000 topics and 16,000 consumer groups per broker](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- **c6.32u128g.cluster.x86** or **c6.32u128g.cluster.arm**: Max. 400 topics and 800 consumer groups per broker](tag:hcs,fcs,hcs_oemout)
    [- **rocketmq.b1.large.1**: RocketMQ 5.x basic edition single-node flavor, instance TPS 500](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,srg)
    [- **rocketmq.b2.large.4**: RocketMQ 5.x basic edition cluster flavor, instance TPS 2,000](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,srg)
    [- **rocketmq.b2.large.8**: RocketMQ 5.x basic edition cluster flavor, instance TPS 4,000](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,srg)
    [- **rocketmq.b2.large.12**: RocketMQ 5.x basic edition cluster flavor, instance TPS 6,000](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,srg)
    [- **rocketmq.p1.large.1**: RocketMQ 5.x professional edition single-node flavor, instance TPS 500](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- **rocketmq.p2.large.8**: RocketMQ 5.x professional edition cluster flavor, instance TPS 4,000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- **rocketmq.p2.large.12**: RocketMQ 5.x professional edition cluster flavor, instance TPS 6,000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- **rocketmq.p2.large.20**: RocketMQ 5.x professional edition cluster flavor, instance TPS 10,000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- **rocketmq.p2.large.40**: RocketMQ 5.x professional edition cluster flavor, instance TPS 20,000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- **rocketmq.p2.large.100**: RocketMQ 5.x professional edition cluster flavor, instance TPS 50,000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- **rocketmq.p2.large.150**: RocketMQ 5.x professional edition cluster flavor, instance TPS 75,000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- **rocketmq.p2.large.200**: RocketMQ 5.x professional edition cluster flavor, instance TPS 100,000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- **rocketmq.p2.large.300**: RocketMQ 5.x professional edition cluster flavor, instance TPS 150,000](tag:hws,hws_eu,hws_hk,ctc,srg)
    **Default Value**
    N/A
  --type
    optional    string    query    **Definition**
    Product type.
    **Constraints**
    N/A
    **Range**
    - **advanced**:[ Huawei Cloud service type.](tag:hws,hws_hk)[ Service type.](tag:ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,cmcc,hk_tm,hcs,fcs,hcs_oemout,ax,srg)
    - [**dec**: Dedicated cloud service type.](tag:hws,hws_hk)
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RocketMQ ListEngineProducts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ ListEngineProducts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "engine": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "product_id": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RocketMQ ListEngineProducts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    number    **Definition**
    Total number.
    **Constraints**
    N/A
    **Range**
    ≥ 0
    **Default Value**
    N/A
  next_offset
    integer    **Definition**
    Offset of the next page.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  previous_offset
    integer    **Definition**
    Offset of the previous page.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  engine
    string    **Definition**
    Engine type.
    **Constraints**
    N/A
    **Range**
    - **rocketmq**: RocketMQ message engine.
    - **reliability**: RocketMQ message engine alias.
    **Default Value**
    N/A
  versions.[N]
    array<string>    **Definition**
    Supported versions.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  products.[N].type
    string    **Definition**
    Product type.
    **Constraints**
    N/A
    **Range**
    [- **single**: 4.8.0 single-node.](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- **cluster**: 4.8.0 cluster](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- **single.basic**: 5.x single-node basic edition.](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,srg)
    [- **cluster.basic**: 5.x cluster basic edition](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,srg)
    [- **cluster.professional**: 5.x cluster professional edition](tag:hws,hws_eu,hws_hk,ctc,srg)
    **Default Value**
    N/A
  products.[N].product_id
    string    **Definition**
    RocketMQ instance flavors. [x86-based and Arm-based flavors.](tag:hcs,fcs,hcs_oemout)[This API is shared with other engines, so product flavors of other RocketMQ versions may be returned.](tag:dt)
    
    **Constraints**
    N/A
    
    **Range**
    [If **type** is **single.basic**, select single-node flavors. If **type** is **cluster.basic**, select cluster flavors.](tag:dt)
    [- **c6.2u8g.cluster.x86** or **c6.2u8g.cluster.arm**: Max. 50 partitions and 100 consumer groups per broker](tag:fcs)
    [- **c6.4u8g.cluster.small**: Max. 2,000 topics and 2,000 consumer groups per broker](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- **c6.4u8g.cluster**: Max. 4,000 topics and 4,000 consumer groups per broker](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- **c6.4u16g.cluster.x86** or **c6.4u16g.cluster.arm**: Max. 100 partitions and 200 consumer groups per broker](tag:hcs,hcs_oemout)
    [- **c6.8u16g.cluster**: Max. 8,000 topics and 8,000 consumer groups per broker](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- **c6.8u32g.cluster.x86** or **c6.8u32g.cluster.arm**: Max. 200 topics and 400 consumer groups per broker](tag:hcs,fcs,hcs_oemout)
    [- **c6.12u24g.cluster**: Max. 12,000 topics and 12,000 consumer groups per broker](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- **c6.16u64g.cluster.x86** or **c6.16u64g.cluster.arm**: Max. 300 topics and 600 consumer groups per broker](tag:hcs,fcs,hcs_oemout)
    [- **c6.16u32g.cluster**: Max. 16,000 topics and 16,000 consumer groups per broker](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- **c6.32u128g.cluster.x86** or **c6.32u128g.cluster.arm**: Max. 400 topics and 800 consumer groups per broker](tag:hcs,fcs,hcs_oemout)
    [- **rocketmq.b1.large.1**: RocketMQ 5.x basic edition single-node flavor, instance TPS 500](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,srg)
    [- **rocketmq.b2.large.4**: RocketMQ 5.x basic edition cluster flavor, instance TPS 2,000](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,srg)
    [- **rocketmq.b2.large.8**: RocketMQ 5.x basic edition cluster flavor, instance TPS 4,000](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,srg)
    [- **rocketmq.b2.large.12**: RocketMQ 5.x basic edition cluster flavor, instance TPS 6,000](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,srg)
    [- **rocketmq.p1.large.1**: RocketMQ 5.x professional edition single-node flavor, instance TPS 500](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- **rocketmq.p2.large.8**: RocketMQ 5.x professional edition cluster flavor, instance TPS 4,000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- **rocketmq.p2.large.12**: RocketMQ 5.x professional edition cluster flavor, instance TPS 6,000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- **rocketmq.p2.large.20**: RocketMQ 5.x professional edition cluster flavor, instance TPS 10,000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- **rocketmq.p2.large.40**: RocketMQ 5.x professional edition cluster flavor, instance TPS 20,000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- **rocketmq.p2.large.100**: RocketMQ 5.x professional edition cluster flavor, instance TPS 50,000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- **rocketmq.p2.large.150**: RocketMQ 5.x professional edition cluster flavor, instance TPS 75,000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- **rocketmq.p2.large.200**: RocketMQ 5.x professional edition cluster flavor, instance TPS 100,000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- **rocketmq.p2.large.300**: RocketMQ 5.x professional edition cluster flavor, instance TPS 150,000](tag:hws,hws_eu,hws_hk,ctc,srg)
    **Default Value**
    N/A
  products.[N].ecs_flavor_id
    string    **Definition**
    ID of an ECS flavor.[ The specifications list of ECS can be referred. DMS can be adapted with general computing-plus C6 series and later. RocketMQ 5.x CPU/memory ratio is 1:4.](tag:ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,hcs,fcs,dt,hcs_oemout,srg)
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  products.[N].billing_code
    string    **Definition**
    CBC flavor code.
    **Constraints**
    N/A
    **Range**
    [- **dms.platinum.c6**: Huawei Cloud billing mode.](tag:hws,hws_hk)[ Billing mode.](tag:ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,cmcc,hk_tm,hcs,fcs,hcs_oemout,ax,srg)
    [- **dms.rocketmq.basic.single.tps**: single-node RocketMQ 5.x basic edition.](tag:ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,hcs,fcs,dt,hcs_oemout,srg)
    [- **dms.rocketmq.basic.cluster.tps**: cluster RocketMQ 5.x basic edition.](tag:ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,hcs,fcs,dt,hcs_oemout,srg)
    [- **dms.rocketmq.pro.single.tps**: single-node RocketMQ 5.x professional edition.](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- **dms.rocketmq.pro.cluster.tps**: cluster RocketMQ 5.x professional edition.](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- **dms.platinum.c6.dec**: Dedicated cloud billing mode.](tag:hws,hws_hk)
    **Default Value**
    N/A
  products.[N].arch_types.[N]
    array<string>    **Definition**
    Architecture type.
    **Constraints**
    N/A
    **Range**
    - **X86**
    - **ARM**
    **Default Value**
    N/A
  products.[N].charging_mode.[N]
    array<string>    **Definition**
    Billing mode.
    **Constraints**
    N/A
    **Range**
    - **monthly**
    - **hourly**
    **Default Value**
    N/A
  products.[N].ios.[N].available_zones.[N]
    array<string>    **Definition**
    AZ list.[ For RocketMQ 5.x basic edition: Select one AZ for a single-node instance and one or two AZs for a cluster one.](tag:ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,hcs,fcs,dt,hcs_oemout,srg)
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  products.[N].ios.[N].unavailable_zones.[N]
    array<string>    **Definition**
    Unavailable AZ list.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  products.[N].ios.[N].io_spec
    string    **Definition**
    Storage flavor code.
    **Constraints**
    N/A
    **Range**
    - **dms.physical.storage.high.v2**: high I/O disk
    - **dms.physical.storage.ultra.v2**: ultra-high I/O disk
    [- **dms.physical.storage.general**: general-purpose SSD](tag:hws,hws_hk,dt,ctc,ax)
    [- **dms.physical.storage.extreme**: extreme SSD](tag:hws,hws_hk,dt,ctc,ax)
    **Default Value**
    N/A
  products.[N].ios.[N].type
    string    **Definition**
    Service type to which storage belongs.
    **Constraints**
    N/A
    **Range**
    evs
    **Default Value**
    N/A
  products.[N].support_features.[N]
    array<string>    **Definition**
    Supported feature list.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  products.[N].properties.max_topic
    string    **Definition**
    Maximum number of topics.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  products.[N].properties.broker_num
    string    **Definition**
    Broker quantity.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  products.[N].properties.core
    string    **Definition**
    Number of billing cores of an entire instance.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  products.[N].properties.max_consumer
    string    **Definition**
    Maximum number of consumers in an instance.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  products.[N].properties.rcu
    string    **Definition**
    Traffic unit, rcu × max_tpc_per_rcu = Maximum flavor TPS.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  products.[N].properties.max_storage
    string    **Definition**
    Maximum storage space, in GB.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  products.[N].properties.max_storage_per_node
    string    **Definition**
    Maximum storage space of each node, in GB.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  products.[N].properties.product_alias
    string    **Definition**
    Alias of **product_id**.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  products.[N].properties.max_tps_per_rcu
    string    **Definition**
    Maximum TPS of each RCU.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  products.[N].properties.max_tps_per_broker
    string    **Definition**
    Maximum TPS per broker.
    **Constraints**
    N/A
  products.[N].properties.step_length
    string    **Definition**
    Number of brokers to be added or reduced each time.
    **Constraints**
    N/A
  products.[N].properties.engine_versions
    string    **Definition**
    Message engine version.
    
    **Constraints**
    N/A
    
    **Range**
    [- **4.8.0**](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- **5.x**](tag:hws,hws_eu,hws_hk,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,srg)
    **Default Value**
    N/A
  products.[N].properties.min_storage
    string    **Definition**
    Minimum storage space, in GB.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  products.[N].properties.min_storage_per_node
    string    **Definition**
    Minimum storage per node. Unit: GB.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  products.[N].properties.max_broker
    string    **Definition**
    Maximum number of brokers.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  products.[N].properties.max_topic_per_broker
    string    **Definition**
    Maximum number of topics that can be created on each broker.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  products.[N].properties.max_consumer_per_broker
    string    **Definition**
    Maximum number of consumers on each broker.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  products.[N].properties.min_broker
    string    **Definition**
    Minimum number of brokers.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  products.[N].qingtian_incompatible
    boolean    **Definition**
    Whether the instance is a QingTian one.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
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
        "broker_num": "string",
        "core": "string",
        "engine_versions": "string",
        "max_broker": "string",
        "max_consumer": "string",
        "max_consumer_per_broker": "string",
        "max_storage": "string",
        "max_storage_per_node": "string",
        "max_topic": "string",
        "max_topic_per_broker": "string",
        "max_tps_per_broker": "string",
        "max_tps_per_rcu": "string",
        "min_broker": "string",
        "min_storage": "string",
        "min_storage_per_node": "string",
        "product_alias": "string",
        "rcu": "string",
        "step_length": "string"
      },
      "qingtian_incompatible": true,
      "support_features": [
        "string"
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
