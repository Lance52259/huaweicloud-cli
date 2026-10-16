# ChangeVolumeChargeMode

将挂载状态下的云硬盘的计费模式有按需转成包周期，且到期时间和挂载的虚拟机保持一致。

- Service: EVS (EVS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/cloudvolumes/change-charge-mode`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --volume_ids.[N]
    required    array<string>    body    要修改计费模式的云硬盘id列表，可以填写多个
  --bss_param.charging_mode
    optional    string    body    收费模式，只支持预付费。
    - prepaid
  --bss_param.is_auto_pay
    optional    boolean    body    云硬盘的计费模式转成包周期后，是否自动支付
  --bss_param.is_auto_renew
    optional    boolean    body    是否自动续费
  --bss_param.period_num
    optional    integer    body    收费单位对应的数量，1年、1个月
  --bss_param.period_type
    optional    string    body    收费单位，可填年、月
  --bss_param.promoinfo
    optional    string    body    优惠信息，内部参数，console调用时传过来。
  --server_id
    optional    string    body    云硬盘所挂载的虚拟机id, 如果volume_ids中没有多挂载的共享云硬盘，则此参数可无需填写。
```

## Examples

1. Run `hcloud EVS ChangeVolumeChargeMode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EVS ChangeVolumeChargeMode --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bss_param": {
      "charging_mode": "value",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 1,
      "period_type": "value",
      "promoinfo": "value"
    },
    "server_id": "value",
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
hcloud EVS ChangeVolumeChargeMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_id": "CS22011914454HQTU"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
