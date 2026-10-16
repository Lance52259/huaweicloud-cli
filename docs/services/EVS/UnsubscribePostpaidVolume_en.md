# UnsubscribePostpaidVolume

退订包周期计费模式的云硬盘，有如下约束：
-  系统盘、启动盘不可使用当前接口退订，必须和弹性云服务器一起退订
-  接口的请求body体最多可以传60个云硬盘id

- Service: EVS (EVS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/cloudvolumes/unsubscribe`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --volume_ids.[N]
    required    array<string>    body    退订包周期云硬盘的结果。
```

## Examples

1. Run `hcloud EVS UnsubscribePostpaidVolume --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EVS UnsubscribePostpaidVolume --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "volume_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud EVS UnsubscribePostpaidVolume --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  [N].results.[N].volume_id
    string    卷id对应的结果
  [N].results.[N].order_id
    string    卷id对应的退订订单id，如果是已到期的云硬盘退订，则不显示此字段。
  [N].results.[N].result
    string    volume_id对应的退订结果，只有SUCCESS 和 FAIL两种结果。
  [N].results.[N].fail_reason
    string    当result为FAIL时，此字段显示具体的失败原因。 result为SUCCESS时，不显示此字段。
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "results": [
    {
      "order_id": "CS23021116385NAOR",
      "result": "SUCCESS",
      "volume_id": "8739ca48-1b86-46aa-9059-38623ee1346c"
    },
    {
      "fail_reason": "INTERNAL ERROR, please contact customer service",
      "result": "FAIL",
      "volume_id": "fc7d594d-e78f-49a8-ab6e-90ee6b560cb0"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
