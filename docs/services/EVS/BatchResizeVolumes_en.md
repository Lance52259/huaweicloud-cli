# BatchResizeVolumes

对按需或者包周期云硬盘进行批量扩容。
[在批量扩容存在包周期云硬盘的场景下：](tag:hws)
- [如果您需要查看订单可用的优惠券，请参考"[查询订单可用优惠券](https://support.huaweicloud.com/api-oce/zh-cn_topic_0092953630.html)"。](tag:hws)
- [如果您需要支付订单，请参考"[支付包周期产品订单](https://support.huaweicloud.com/api-oce/api_order_00030.html)"。](tag:hws)
- [如果您需要退订该包周期资源，请参考“[退订包周期资源](https://support.huaweicloud.com/api-oce/zh-cn_topic_0082522030.html)”。](tag:hws)

- Service: EVS (EVS)
- API Version: v2
- Request: `POST /v5/{{project_id}}/volumes/batch-extend`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --volumes.[N].id
    required    string    body    The disk ID.
  --volumes.[N].new_size
    required    integer    body    The new disk size, in GiB. This parameter value must be greater than the original disk size and less than the maximum size allowed for a disk.
    The maximum disk size:
    - Data disk: 32,768 GiB
    - System disk: 1,024 GiB
  --bss_param.cloud_service_console_url
    optional    string    body    The URL used to switch to the cloud service console to view information after the subscription is complete.
  --bss_param.is_auto_pay
    optional    string    body    Whether to pay immediately. This parameter is valid only when the disk is billed on a yearly/monthly basis. The default value is **false**.
    Values:
    - **true**: An order is immediately paid from the account balance.
    - **false**: An order is not paid immediately after being created.
  --bss_param.order_id
    optional    string    body    The order ID. This parameter is returned when the disk is billed on a yearly/monthly basis.> > > If you need to pay for the order, see "Paying for the Order of Yearly/Monthly Resources."
  --bss_param.promotion_info
    optional    string    body    The discount information.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EVS BatchResizeVolumes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EVS BatchResizeVolumes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bss_param": {
      "cloud_service_console_url": "string",
      "is_auto_pay": "false",
      "order_id": "string",
      "promotion_info": "string"
    },
    "volumes": [
      {
        "id": "string",
        "new_size": 0
      }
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
hcloud EVS BatchResizeVolumes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    The task ID. This parameter is returned when the disk is billed on a pay-per-use basis.
    
    > 
    
    > 
    
    >
    >[To query the task status, see [Querying Task Status](https://support.huaweicloud.com/en-us/api-evs/evs_04_0054.html).](tag:hws)
    >[To query the task status, see [Querying Task Status](https://support.huaweicloud.com/intl/en-us/api-evs/evs_04_0054.html).](tag:hws_hk)
  order_id
    string    The order ID. This parameter is returned when the disk is billed on a yearly/monthly basis.
    
    > 
    
    > 
    
    >[If you need to pay for the order, see "Paying for the Order of Yearly/Monthly Resources."](tag:hws)
    >[If you need to pay for the order, see [Paying Yearly/Monthly Product Orders](https://support.huaweicloud.com/intl/en-us/api-oce/api_order_00016.html).](tag:hws_hk)
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "70a599e0-31e7-49b7-b260-868f441e862b",
  "order_id": "CS2301051020S361R"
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
