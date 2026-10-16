# ResizeInstance

Modifying the specifications of the IoTDA instance.

- Service: IoTDM (IoTDM)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/iotda-instances/{{instance_id}}/resize`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Parameter description**: instance ID.
    **Value**: Enter up to 36 characters, including lowercase letters (a-f), digits, and hyphens (-).
  --flavor.type
    required    string    body    **Parameter description**: specification name of the IoTDA instance to create. For details, see [[Specifications](https://support.huaweicloud.com/intl/en-us/productdesc-iothub/iot_04_0014.html)](tag:hws_hk).
  --delay
    optional    boolean    body    **Parameter description**: whether to changing the billing information of a device instance in the delayed mode. To delay the change, you need to set the change time window of the instance first.
    **Options**:
    - **true**: The change is delayed. The specification change task will be executed in the specified change time window.
    - **false**: The specification change task is executed immediately.
  --flavor.size
    optional    integer    body    **Parameter description**: unit number of the standard IoTDA instances to create. For details, see [[Specifications](https://support.huaweicloud.com/intl/en-us/productdesc-iothub/iot_04_0014.html)](tag:hws_hk). This parameter is mandatory when **instance_type** is set to **standard**.
  --is_auto_pay
    optional    boolean    body    **Parameter description**: whether to automatically pay from the customer's account. This parameter can be specified during specifications change of a yearly/monthly instance. This parameter does not affect the payment mode of automatic renewal.
    **Value**: **true**: automatic payment. Fees are automatically deducted from the account balance. **false**: default value. Orders are submitted but not paid. [Pay for the order by referring to [Paying Yearly/Monthly Product Orders](https://support.huaweicloud.com/intl/en-us/api-bpconsole/api_order_00030.html) or on the Huawei Cloud official website.] (tag:hws)
```

## Examples

1. Run `hcloud IoTDM ResizeInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDM ResizeInstance --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "delay": true,
    "flavor": {
      "size": 1,
      "type": "value"
    },
    "is_auto_pay": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTDM ResizeInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  order_id
    string    **Parameter description**: order ID. This parameter is returned when a yearly/monthly instance is modified. This parameter is left blank when a pay-per-use instance is modified. For details about how to check the order details, see [[Querying Order Details](https://support.huaweicloud.com/intl/en-us/api-bpconsole/en-us_topic_0075746564.html)]. (tag:hws)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_id": "CS22121614500ABCD"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
