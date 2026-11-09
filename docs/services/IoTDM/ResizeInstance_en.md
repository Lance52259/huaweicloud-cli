# ResizeInstance

Modifying the specifications of the IoTDA instance.

- Service: IoTDM (IoTDM)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/iotda-instances/{{instance_id}}/resize`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDM ResizeInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDM ResizeInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "delay": "false",
    "flavor": {
      "size": 1,
      "type": "iotda.standard.s1"
    },
    "is_auto_pay": "true"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDM ResizeInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
