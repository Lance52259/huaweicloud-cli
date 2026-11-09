# ResizeInstancesFlavor

This API is used to change the specifications of a GaussDB instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/flavor`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --flavor_ref
    required    string    body    **Definition**:
    New specification code. 
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --cn_concurrent_resize_num
    optional    integer    body    **Definition**:
    Number of concurrent CN specification changes.
    You can increase the number of CN specification change operations that can be performed concurrently to speed up the specification change. The default value is recommended. If you need to adjust the number, evaluate the workload changes of remaining CNs based on the current system load to ensure that the service stability and interruption duration are within acceptable ranges.
    **Constraints**:
    This parameter takes effect only for instances in the independent deployment model.
    **Range**:
    [1,floor(Total number of CNs/2)]. Specifications of up to 20 CNs can be changed in a single batch.
    **Default Value**:
    1
  --dn_concurrent_resize_num
    optional    integer    body    **Definition**:
    Number of concurrent DN specification changes.
    You can increase the number of DN specification change operations that can be performed concurrently to speed up the specification change. The default value is recommended. If you need to adjust the number, evaluate the number of DN switchovers in a short period based on the current system load to ensure that the service stability and interruption duration are within acceptable ranges.
    **Constraints**:
    N/A
    **Range**:
    - [1,Total number of shards] when the total number of shards is less than or equal to 5.
    - [1,max(floor(Number of shards/2),5)] when the total number of shards is greater than 5. Specifications of up to 20 DN shards can be changed in a single batch.
    
    **Default Value**:
    The default value varies depending on the total number of shards in an instance:
    - When the instance contains five or fewer shards, the specifications of all shards are changed together by default.
    - When the instance contains more than five shards, the specifications of five shards are changed at a time by default, with the final batch possibly containing fewer than five shards.
  --is_auto_pay
    optional    boolean    body    **Definition**:
    Whether the order will be automatically paid after yearly/monthly instances are created. This parameter does not affect the payment mode of automatic renewal.
    **Constraints**:
    N/A
    **Range**:
    - true: The order is automatically paid from the account.
    - false: The order is manually paid from the account.
    
    **Default Value**:
    false
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ResizeInstancesFlavor --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ResizeInstancesFlavor --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cn_concurrent_resize_num": 0,
    "dn_concurrent_resize_num": 0,
    "flavor_ref": "string",
    "is_auto_pay": true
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
hcloud GaussDBforopenGauss ResizeInstancesFlavor --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    Task ID. For pay-per-use DB instances, only the task ID is returned.
  order_id
    string    Order ID. This parameter is returned only when you change a yearly/monthly DB instance.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "2b414788a6004883a02390e2eb0ea227"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
