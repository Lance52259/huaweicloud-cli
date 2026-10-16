# OperateScriptJob

Operation type: Cancel Instance, Skip Batch, Cancel Entire Work Order, Suspend Entire Work Order, Continue Entire Work Order

- Service: COC (COC)
- API Version: v1
- Request: `PUT /v1/job/script/orders/{{execute_uuid}}/operation`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud COC OperateScriptJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC OperateScriptJob --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "batch_index": 1,
    "instance_id": 1,
    "operation_type": "value"
  },
  "path": {
    "execute_uuid": "value"
  }
}
```

```bash
hcloud COC OperateScriptJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
