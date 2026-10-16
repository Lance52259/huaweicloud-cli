# RetypeVolume

对按需或者包周期云硬盘进行磁盘类型变更。
[在磁盘类型变更包周期云硬盘的场景下：](tag:hws)
- [如果您需要查看订单可用的优惠券，请参考"[查询订单可用优惠券](https://support.huaweicloud.com/api-oce/zh-cn_topic_0092953630.html)"。](tag:hws)
- [如果您需要支付订单，请参考"[支付包周期产品订单](https://support.huaweicloud.com/api-oce/api_order_00030.html)"。](tag:hws)
- [如果您需要查询订单的资源开通详情，请参考"[查询订单的资源开通详情](https://support.huaweicloud.com/api-oce/api_order_00001.html)"。](tag:hws)
- [如果您需要退订该包周期资源，请参考“[退订包周期资源](https://support.huaweicloud.com/api-oce/zh-cn_topic_0082522030.html)”。](tag:hws)

- Service: EVS (EVS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/volumes/{{volume_id}}/retype`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --volume_id
    required    string    path    磁盘ID。
  --os-retype.new_type
    required    string    body    retype to the specified EVS disk type.
  --bssParam.cloudServiceConsoleURL
    optional    string    body    订购订单支付完成后，客户可以通过此URL跳转到云服务Console页面查看信息。
  --bssParam.isAutoPay
    optional    string    body    功能说明：是否立即支付。该参数只有在云硬盘为包周期的情况下有意义。默认值为false
    取值范围：
    * true：立即支付，从帐户余额中自动扣费
    * false：不立即支付，创建订单暂不支付
  --os-retype.architecture_type
    optional    string    body    If the value is arm or x86, the disk is retype to the storage pool of the specified architecture.
  --os-retype.iops
    optional    integer    body    EVS disk IOPS size
  --os-retype.metadata.{*}
    optional    string    body    metadata。
  --os-retype.throughput
    optional    integer    body    EVS disk throughput
```

## Examples

1. Run `hcloud EVS RetypeVolume --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EVS RetypeVolume --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bssParam": {
      "cloudServiceConsoleURL": "value",
      "isAutoPay": "value"
    },
    "os-retype": {
      "architecture_type": "value",
      "iops": 1,
      "metadata": {
        "{*}": "value"
      },
      "new_type": "value",
      "throughput": 1
    }
  },
  "path": {
    "project_id": "value",
    "volume_id": "value"
  }
}
```

```bash
hcloud EVS RetypeVolume --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    任务ID，云硬盘为按需计费时返回该参数。
    > 说明：
    > 
    > 如果需要查询job的状态，请参考："[查询job的状态](https://support.huaweicloud.com/api-evs/evs_04_0054.html)"。
  order_id
    string    订单ID，云硬盘为包周期计费时返回该参数。
    > 说明：
    > 
    > - 如果您需要支付订单，请参考："[支付包周期产品订单](https://support.huaweicloud.com/api-oce/zh-cn_topic_0075746561.html)"。
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "4011af9965d85d3c0165d8628c650007"
}
```
### Error response example (HTTP 400)

```json
{
  "error": {
    "code": "XXX",
    "message": "XXXX"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
