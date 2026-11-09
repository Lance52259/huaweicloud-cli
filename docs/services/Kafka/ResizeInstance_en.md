# ResizeInstance

This API is used to increase the specifications of an instance.[ Currently, this API can be only used to increase the specifications of pay-per-use instances.](tag:hws,hws_hk,ctc,cmcc,hws_eu)

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/extend`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --new_broker_num
    optional    integer    body    Number of cluster nodes after the specifications are changed.
  --new_product_id
    optional    string    body    Product ID after the specifications are changed.
    This parameter must be specified for **vertical** expansion (scale-up).
    Obtain the product ID from [Querying Product Specifications List](ListEngineProducts.xml).
  --new_spec_code
    optional    string    body    Specification ID after the change.
    If only the disk size is expanded, the specification ID remains unchanged.
  --new_storage_space
    optional    integer    body    Message storage space in GB after the change.
    The disk capacity can only be set to an integer multiple of 100. If the bandwidth is expanded, **new_storage_space** cannot be smaller than the minimum disk size specified by the bandwidth.
  --oper_type
    optional    string    body    Expansion Type.
    The new specifications support the following types: **horizontal**, **vertical**, **node**, and **storage**.
  --publicip_id
    optional    string    body    ID of the EIP bound to the instance. [To obtain the EIP ID, call the API for querying the EIP list by referring to [[Elastic IP API Reference](https://support.huaweicloud.com/api-eip/ListPublicipsV3.html)](tag:hws)[[Elastic IP API Reference](https://support.huaweicloud.com/intl/en-us/api-eip/ListPublicipsV3.html)](tag:hws_hk)[[Elastic IP API Reference](https://support.huaweicloud.com/eu/api-eip/ListPublicipsV3.html)](tag:hws_eu)[*Elastic IP API Reference*](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,srg,dt,ocb,hws_ocb,hcs,fcs).](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,srg,dt,ocb,hws_ocb,hcs,fcs,hws,hws_hk,hws_eu)
    Use commas (,) to separate multiple EIP IDs.
    To increase specifications when public access is enabled, this parameter is mandatory.
  --second_tenant_subnet_id
    optional    string    body    New brokers use the standby subnet ID in instance expansion.
    
    This value is transferred when a standby subnet is used in instance expansion.
    
    Contact customer service to use the value.
  --tenant_ips.[N]
    optional    array<string>    body    Private IP address.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka ResizeInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka ResizeInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "new_broker_num": 0,
    "new_product_id": "string",
    "new_spec_code": "string",
    "new_storage_space": 0,
    "oper_type": "string",
    "publicip_id": "string",
    "second_tenant_subnet_id": "string",
    "tenant_ips": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Kafka ResizeInstance --cli-profile=profileName --cli-jsonInput=request.json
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
