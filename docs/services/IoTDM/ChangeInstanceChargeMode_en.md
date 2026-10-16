# ChangeInstanceChargeMode

Changing the billing mode of an IoTDA instance. The pay-per-use billing mode can be changed to yearly/monthly.
Available only when the instance specifications support the yearly/monthly billing mode. For details about the supported instance specifications, see [[Specifications](https://support.huaweicloud.com/intl/en-us/productdesc-iothub/iot_04_0014.html)](tag:hws_hk).

- Service: IoTDM (IoTDM)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/iotda-instances/{{instance_id}}/change-charge-mode`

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
  --period_num
    required    integer    body    **Parameter description**: number of periods for subscribing to an IoTDA instance. This parameter is valid and mandatory only when **charge_mode** is set to **prePaid**.
    **Value**: If **period_type** is set to **month**, the value ranges from 1 to 9. If **period_type** is set to **year**, the value ranges from 1 to 3.
  --period_type
    required    string    body    **Parameter description**: period type of the subscribed IoTDA instance. This parameter is valid and mandatory only when **charge_mode** is set to **prePaid**.
    **Options**:
    - **month**
    - **year**
  --is_auto_pay
    optional    boolean    body    **Parameter description**: whether to automatically pay from the customer's account. This parameter can be specified when a yearly/monthly instance is created. This parameter does not affect the payment mode of automatic renewal.
    **Value**: **true**: automatic payment. Fees are automatically deducted from the account balance. **false**: default value. Orders are submitted but not paid.
  --is_auto_renew
    optional    boolean    body    **Parameter description**: whether to automatically renew the subscription, specified during yearly/monthly instance creation. The renewal period is the same as the original period, and the payment is automatically made during the renewal.
    **Options**:
    - **true**
    - **false** (default value)
```

## Examples

1. Run `hcloud IoTDM ChangeInstanceChargeMode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDM ChangeInstanceChargeMode --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "is_auto_pay": true,
    "is_auto_renew": true,
    "period_num": 1,
    "period_type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTDM ChangeInstanceChargeMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  order_id
    string    **Parameter description**: order ID. For details about how to check the order details, see [[Querying Order Details](https://support.huaweicloud.com/intl/en-us/api-bpconsole/en-us_topic_0075746564.html)]. (tag:hws)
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
