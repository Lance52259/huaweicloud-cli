# ResizeInstance

This API is used to change instance specifications.

[** Currently, this API can only be used to change specifications of pay-per-use instances. **](tag:hws,hws_hk,ctc,cmcc,ax)

- Service: RocketMQ (RocketMQ)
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
    required    string    path    **Definition**
    Message engine type. **rocketmq** is available.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --oper_type
    required    string    body    **Definition**
    Change type.
    **Constraints**
    N/A
    **Range**
    [- **storage**: Expand the storage without changing the broker quantity.](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,fcs,dt,cmcc,ax,srg)
    - **horizontal**: [Scale up the RocketMQ 5.x instance specification.](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,fcs,dt,srg)[Increase the RocketMQ 4.8.0 broker quantity.](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,fcs,cmcc,ax)
    [- **vertical**: Scale up the broker flavor without changing the broker quantity and storage. Only available for RocketMQ 4.8.0.](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,fcs,cmcc,ax,srg)
    **Default Value**
    N/A
  --new_broker_num
    optional    integer    body    **Definition**
    Broker quantity
    **Constraints**
    This parameter is mandatory when **oper_type** is set to **horizontal**.
    **Range**
    N/A
    **Default Value**
    N/A
  --new_product_id
    optional    string    body    **Definition**
    New product ID
    **Constraints**
    [- For RocketMQ 5.x: this parameter is valid and mandatory if **oper_type** is set to **horizontal**. Specification changes are only for cluster instances.](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,fcs,dt,srg)
    [- For RocketMQ 4.8.0: this parameter is valid and mandatory if **oper_type** is set to **vertical**. Specification changes are only for cluster instances.](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,fcs,cmcc,ax)
    **Range**
    N/A
    **Default Value**
    N/A
  --new_storage_space
    optional    integer    body    **Definition**
    New storage specification
    **Constraints**
    This parameter is valid and mandatory when **oper_type** is set to **storage**.
    
    [- If **oper_type** is set to **storage**, the storage space of each broker must be expanded by at least 100 GB.](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,fcs,dt,cmcc,ax,srg)
    
    - If **oper_type** is set to **horizontal**, the storage space of each broker remains unchanged.
    **Range**
    N/A
    **Default Value**
    N/A
  --publicip_id
    optional    string    body    **Definition**
    ID of the EIP bound to the instance. Use commas (,) to separate multiple EIP IDs.
    **Constraints**
    This parameter is mandatory when **oper_type** is **horizontal** and public access is enabled.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RocketMQ ResizeInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ ResizeInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "new_broker_num": 5,
    "new_product_id": "c6.4u8g.cluster",
    "new_storage_space": 600,
    "oper_type": "[vertical](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,fcs,dt,cmcc,ax,srg)[horizontal](tag:hcs,fcs,hcs_oemout)",
    "publicip_id": "********-88fc-4a8c-86d0-************,********-16af-455d-8d54-************,********-3d69-4367-95ab-************"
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
hcloud RocketMQ ResizeInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    **Definition**
    ID of the specification modification task.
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
  "job_id": "93b94287-728d-4bb1-a158-cb66cb0854e7"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
