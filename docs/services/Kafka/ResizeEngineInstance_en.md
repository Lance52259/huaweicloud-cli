# ResizeEngineInstance

This API is used to modify instance specifications.[ Currently, this API can only be used to increase specifications of pay-per-use instances.](tag:hws,hws_hk,ctc,cmcc,hws_eu)

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/extend`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine
    required    string    path    Message engine.
  --instance_id
    required    string    path    Instance ID.
  --oper_type
    required    string    body    Change type.
    
    Value range:
      - **storage**: Expand the storage space without adding brokers.
    
      - **horizontal**: Add brokers without resizing the storage space of each broker.
    
      [- **vertical**: Scale up the broker flavor without changing the broker quantity and storage.](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,dt,fcs,sbc,hk_sbc,hcs,ax,srg)
  --new_broker_num
    optional    integer    body    This parameter is valid only when **oper_type** is set to **horizontal**.
    
    [Range: A maximum of 50 brokers are supported.](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,ax)
  --new_product_id
    optional    string    body    New product ID for scale-up.
    
    This parameter is valid and mandatory when **oper_type** is set to **vertical**.
    
    Obtain the product ID from [Querying Product Specifications List](ListEngineProducts.xml).
  --new_storage_space
    optional    integer    body    New storage space. Note that the disk capacity can only be set to an integer multiple of 100.
    
    Instance storage space = Number of brokers × Storage space of each broker.
    
    This parameter is valid and mandatory when **oper_type** is set to **storage** or **horizontal**.
    
      - If **oper_type** is set to **storage**, the number of brokers remains unchanged, and the storage space of each broker must be expanded by at least 100 GB.
    
      - If **oper_type** is set to **horizontal**, the storage space of each broker remains unchanged.
  --publicip_id
    optional    string    body    ID of the EIP bound to the instance. [To obtain the EIP ID, call the API for querying the EIP list by referring to [[Elastic IP API Reference](https://support.huaweicloud.com/api-eip/ListPublicipsV3.html)](tag:hws)[[Elastic IP API Reference](https://support.huaweicloud.com/intl/en-us/api-eip/ListPublicipsV3.html)](tag:hws_hk)[[Elastic IP API Reference](https://support.huaweicloud.com/eu/api-eip/ListPublicipsV3.html)](tag:hws_eu)[*Elastic IP API Reference*](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,srg,dt,ocb,hws_ocb,hcs,fcs).](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,srg,dt,ocb,hws_ocb,hcs,fcs,hws,hws_hk,hws_eu)
    
    Use commas (,) to separate multiple EIP IDs.
    
    This parameter is mandatory when **oper_type** is set to **horizontal**.
  --second_tenant_subnet_id
    optional    string    body    New brokers use the standby subnet ID in instance expansion.
    
    This value is transferred when a standby subnet is used in instance expansion.
    
    Contact customer service to use the value.
  --tenant_ips.[N]
    optional    array<string>    body    Specified IPv4 private IP addresses.
    
    The number of specified IP addresses must be less than or equal to the number of new brokers.
    
    If the number of specified IP addresses is less than the number of brokers, the unspecified brokers are randomly assigned private IP addresses.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka ResizeEngineInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka ResizeEngineInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "new_broker_num": 0,
    "new_product_id": "string",
    "new_storage_space": 0,
    "oper_type": "string",
    "publicip_id": "string",
    "second_tenant_subnet_id": "string",
    "tenant_ips": [
      {}
    ]
  },
  "path": {
    "engine": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Kafka ResizeEngineInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the specification modification task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "93b94287-728d-4bb1-a158-cb66cb0854e7"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
