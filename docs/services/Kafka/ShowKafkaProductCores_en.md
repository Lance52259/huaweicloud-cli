# ShowKafkaProductCores

This API is used to query the number of vCPUs of a Kafka flavor.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/kafka/products/cores`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --broker_num
    required    string    query    **Definition**
    Broker quantity.
    **Constraints**
    N/A
    **Range**
    - For kafka.2u4g.single.small instances, the suggested value range is 1.
    - For kafka.2u4g.single instances, the suggested value range is 1.
    [- For kafka.2u4g.cluster.small instances, the value range is 3–30.](tag:hws,hws_hk,hws_eu,dt,ax)
    - For kafka.2u4g.cluster instances, the value range is 3–30.
    - For kafka.4u8g.cluster instances, the value range is 3–30.
    - For kafka.8u16g.cluster instances, the value range is 3–50.
    - For kafka.12u24g.cluster instances, the value range is 3–50.
    - For kafka.16u32g.cluster instances, the value range is 3–50.
    **Default Value**
    N/A
  --product_id
    required    string    query    **Definition**
    Product ID.
    **Constraints**
    N/A
    **Range**
    - **s6.2u4g.single.small**: product ID of the kafka.2u4g.single.small flavor
    - **c6.2u4g.single**: product ID of the kafka.2u4g.single flavor
    [- **s6.2u4g.cluster.small**: product ID of the kafka.2u4g.cluster.small flavor](tag:hws,hws_hk,hws_eu,dt,ax)
    - **c6.2u4g.cluster**: product ID of the kafka.2u4g.cluster flavor
    - **c6.4u8g.cluster**: product ID of the kafka.4u8g.cluster flavor
    - **c6.8u16g.cluster**: product ID of the kafka.8u16g.cluster flavor
    - **c6.12u24g.cluster**: product ID of the kafka.12u24g.cluster flavor
    - **c6.16u32g.cluster**: product ID of the kafka.16u32g.cluster flavor
    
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
hcloud Kafka ShowKafkaProductCores --cli-profile=profileName --broker_num=value --product_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  core_num
    integer    **Definition**
    Number of cores.
    **Range**
    N/A
  total_extend_storage_space
    integer    **Definition**
    Estimated storage space. If the entered **broker_num** is less than or equal to the actual value of the current instance, the storage space of the current instance is displayed. Otherwise, the estimated storage space of the instance with the entered **broker_num** is displayed.
    **Range**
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
