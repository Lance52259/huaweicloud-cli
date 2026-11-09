# ResizeEngineInstance

This API is used to modify instance specifications.

[**Currently, this API can only be used to modify specifications of pay-per-use instances.**](tag:hws,hws_hk,ctc,cmcc,hws_eu,ax)

- Service: RabbitMQ (RabbitMQ)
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
    required    string    path    Message engine, which is **rabbitmq**.
  --instance_id
    required    string    path    Instance ID.
  --oper_type
    required    string    body    Change type.
    
    Value range:
    
    - **storage**: Expand the storage space without adding brokers.
    
    - **horizontal**: Add brokers without changing the storage space of each broker.
    
    - **vertical**: Modify the underlying flavor of brokers without adding brokers or storage space.
  --new_broker_num
    optional    integer    body    This parameter is valid only when **oper_type** is set to **horizontal**.
  --new_product_id
    optional    string    body    Flavor, such as **c6.8u16g.cluster**. This parameter is valid and mandatory when **oper_type** is set to **vertical**.
  --new_spec_code
    optional    string    body    Old flavor, such as **dms.instance.rabbitmq.cluster.c3.8u16g**. When **oper_type** is set to **horizontal**, the value is **dms.instance.rabbitmq.cluster.c3.8u16g.5** (5 is the broker quantity.)
  --new_storage_space
    optional    integer    body    New storage space. Note that the disk capacity can only be set to an integer multiple of 100.
    
    This parameter is valid and mandatory when **oper_type** is set to **storage** or **horizontal**.
    
    Instance storage space = Number of brokers × Storage space of each broker.
    
    - If **oper_type** is set to **storage**, the number of brokers remains unchanged, and the storage space of each broker must be expanded by at least 100 GB.
    
    - If **oper_type** is set to **horizontal**, the storage space of each broker remains unchanged.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RabbitMQ ResizeEngineInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RabbitMQ ResizeEngineInstance --skeleton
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
    "oper_type": "string"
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
hcloud RabbitMQ ResizeEngineInstance --cli-profile=profileName --cli-jsonInput=request.json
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
