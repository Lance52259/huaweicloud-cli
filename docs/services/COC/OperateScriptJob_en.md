# OperateScriptJob

Operation type: Cancel Instance, Skip Batch, Cancel Entire Work Order, Suspend Entire Work Order, Continue Entire Work Order

- Service: COC (COC)
- API Version: v1
- Request: `PUT /v1/job/script/orders/{{execute_uuid}}/operation`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Internationalization flag. zh-cn indicates Chinese, and en-us indicates English.
  --x-project-id
    optional    string    header    Project ID. One project corresponds to one region.
  --x-user-profile
    optional    string    header    IAM5.0 user information
  --execute_uuid
    required    string    path    Execution ID of a script service ticket, which is obtained from the response bodies of executeJobScript and ListJobScriptOrders.
  --operation_type
    required    string    body    Operation type: Cancel Instance, Skip Batch, Cancel Entire Work Order, Suspend Entire Work Order, Continue Entire Work Order
    CANCEL_INSTANCE: cancels an instance.
    SkiP_BATCH: skips a batch.
    CANCEL_ORDER: cancels the entire work order.
    PAUSE_ORDER: suspends the entire work order.
    Continue_ORDER: resumes the entire work order.
  --batch_index
    optional    integer    body    Batch No.
  --instance_id
    optional    integer    body    Instance ID
    The field is not iD in script_execute_instance_do.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC OperateScriptJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC OperateScriptJob --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "batch_index": 1,
    "instance_id": 9223,
    "operation_type": "CANCEL_INSTANCE"
  },
  "path": {
    "execute_uuid": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC OperateScriptJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    Execute_uuid of the work order to be operated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "SCT2023121119543302aa91a06"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
