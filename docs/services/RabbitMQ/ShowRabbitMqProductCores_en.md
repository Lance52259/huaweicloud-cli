# ShowRabbitMqProductCores

This API is used to query the number of vCPUs of a RabbitMQ product.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `GET /v2/rabbitmq/products/cores`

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
    - **1**
    - **3**
    - **5**
    - **7**
    **Default Value**
    N/A
  --product_id
    required    string    query    **Definition**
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
  --instance_id
    optional    string    query    **Definition**
    Instance ID. You can call the API for [querying all instances](ListInstancesDetails.xml) to obtain it. The instance ID is in the response body. The instance ID is optional. **total_extend_storage_space** is returned only when the instance ID is entered in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud RabbitMQ ShowRabbitMqProductCores --cli-profile=profileName --broker_num=value --product_id=value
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
