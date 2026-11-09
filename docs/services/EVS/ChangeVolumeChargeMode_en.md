# ChangeVolumeChargeMode

将挂载状态下的云硬盘的计费模式有按需转成包周期，且到期时间和挂载的虚拟机保持一致。

- Service: EVS (EVS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/cloudvolumes/change-charge-mode`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EVS ChangeVolumeChargeMode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EVS ChangeVolumeChargeMode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bss_param": {
      "charging_mode": "prepaid",
      "is_auto_pay": false,
      "is_auto_renew": false,
      "period_num": 1,
      "period_type": "month",
      "promoinfo": "string"
    },
    "server_id": "string",
    "volume_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EVS ChangeVolumeChargeMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
