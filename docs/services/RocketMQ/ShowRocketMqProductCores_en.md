# ShowRocketMqProductCores

This API is used to query the number of cores of a RocketMQ flavor.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/rocketmq/products/cores`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --broker_num
    required    string    query    **Definition**
    Number of brokers.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    1
  --product_id
    required    string    query    **Definition**
    Product ID. [For x86-based flavors, the suffix is .x86; for Arm-based flavors, the suffix is .arm. **single**: single-node; **cluster**: cluster.](tag:hcs,fcs,hcs_oemout)
    
    **Constraints**
    N/A
    
    **Range**
    [If **type** is **single.basic**, select single-node flavors. If **type** is **cluster.basic**, select cluster flavors.](tag:dt)
    [- **c6.2u8g.cluster.x86** or **c6.2u8g.cluster.arm**: Max. 50 partitions and 100 consumer groups per broker](tag:fcs)
    [- **c6.4u8g.cluster.small**: Max. 2,000 topics and 2,000 consumer groups per broker](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- **c6.4u8g.cluster**: Max. 4,000 topics and 4,000 consumer groups per broker](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- **c6.4u16g.cluster.x86** or **c6.4u16g.cluster.arm**: Max. 100 partitions and 200 consumer groups per broker](tag:hcs,fcs,hcs_oemout)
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
  --instance_id
    optional    string    query    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body. The instance ID is optional. **total_extend_storage_space** is returned only when the instance ID is entered in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud RocketMQ ShowRocketMqProductCores --cli-profile=profileName --broker_num=value --product_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  core_num
    integer    **Definition**
    Number of cores.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  total_extend_storage_space
    integer    **Definition**
    Estimated storage space. If the entered **broker_num** is less than or equal to the actual value of the current instance, the storage space of the current instance is displayed. Otherwise, the estimated storage space of the instance with the entered **broker_num** is displayed.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "core_num": 100,
  "total_extend_storage_space": 300
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
