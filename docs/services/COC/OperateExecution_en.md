# OperateExecution

Operation work order.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/executions`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --execution_id
    required    string    body    Work order ID
  --operate_type
    required    string    body    Operation type. The enumerated value is RESUME,TERMINATE,RETRY,SKIP_BATCH
```

## Examples

```bash
hcloud COC OperateExecution --cli-profile=profileName --execution_id=value --operate_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
