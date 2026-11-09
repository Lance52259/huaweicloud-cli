# CreateInstance

This API is used to create an IoTDA instance. For details about the supported instance specifications, see [[Specifications](https://support.huaweicloud.com/intl/en-us/productdesc-iothub/iot_04_0014.html)](tag:hws_hk).
[Constraints:
- Ensure that your account balance is sufficient. This API cannot pay with coupons. When you create a yearly/monthly instance, if your account balance is insufficient, a pending order will be created.
- To use a coupon, set **is_auto_pay** in the request to **false** and pay for the order by referring to [Paying Yearly/Monthly Product Orders](https://support.huaweicloud.com/intl/en-us/api-bpconsole/api_order_00030.html), or pay for the order on the Huawei Cloud official website.
- For details about how to unsubscribe from yearly/monthly resources, see [[Unsubscribing from Yearly/Monthly Resources](https://support.huaweicloud.com/intl/en-us/api-bpconsole/api_order_00019.html)](tag:hws).

- Service: IoTDM (IoTDM)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/iotda-instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --charge_info.charge_mode
    required    string    body    **Parameter description**: payment mode of the instance.
    **Options**:
    - **prePaid**: yearly/monthly
    - **postPaid**: pay-per-use
  --flavor.type
    required    string    body    **Parameter description**: specification name of the IoTDA instance to create. For details, see [[Specifications](https://support.huaweicloud.com/intl/en-us/productdesc-iothub/iot_04_0014.html)](tag:hws_hk).
  --instance_type
    required    string    body    **Parameter description**: type of the instance to be created. For details about instance types, see [[Specifications](https://support.huaweicloud.com/intl/en-us/productdesc-iothub/iot_04_0014.html)](tag:hws_hk).
    **Options**:
    - **standard**
    - **enterprise**
  --name
    required    string    body    **Parameter description**: instance name.
    **Value**: Enter 1 to 64 characters, including letters, digits, underscores (_), and hyphens (-).
  --additional_params.ciphering_algorithm
    optional    string    body    **Parameter description**: encryption algorithm supported by the instance.
    **Options**:
    - **COMMON_ALGORITHM**: common encryption algorithm (international cryptographic algorithms such as RSA and SHA-256)
    - **SM_ALGORITHM**: SM series commercial encryption algorithms (Chinese cryptographic algorithms such as SM2, SM3, and SM4)
  --additional_params.port_info.app_amqps_port
    optional    integer    body    **Parameter description**: AMQP port for application access. The default value is **5671**.
  --additional_params.port_info.app_https_port
    optional    integer    body    **Parameter description**: HTTPS port for application access. The default value is **443**.
  --additional_params.port_info.app_mqtts_port
    optional    integer    body    **Parameter description**: MQTTS port for application access. The default value is **8883**.
  --additional_params.port_info.device_coap_port
    optional    integer    body    **Parameter description**: CoAP port for device access. The default value is **5683**.
  --additional_params.port_info.device_coaps_port
    optional    integer    body    **Parameter description**: CoAPS port for device access. The default value is **5684**.
  --additional_params.port_info.device_https_port
    optional    integer    body    **Parameter description**: HTTPS port for device access. The default value is **443**.
  --additional_params.port_info.device_mqtt_port
    optional    integer    body    **Parameter description**: MQTT port for device access. The default value is **1883**.
  --additional_params.port_info.device_mqtts_port
    optional    integer    body    **Parameter description**: MQTTS port for device access. The default value is **8883**.
  --additional_params.security_group_id
    optional    string    body    **Parameter description**: security group ID of the instance of the enterprise edition. Ensure that port 22 (Linux SSH login), port 3389 (Windows remote login), and ICMP (Ping) have been enabled for the selected security group.
  --additional_params.smn_topic_urn
    optional    string    body    **Parameter description**: SMN topic URN. When an instance of the enterprise edition is successfully created, the platform sends notifications through this topic.
  --additional_params.subnet_id
    optional    string    body    **Parameter description**: subnet ID of the instance of the enterprise edition.
  --additional_params.vpc_id
    optional    string    body    **Parameter description**: VPC ID of the instance of the enterprise edition.
  --charge_info.is_auto_pay
    optional    boolean    body    **Parameter description**: whether to automatically pay from the customer's account. This parameter can be specified when a yearly/monthly instance is created. This parameter does not affect the payment mode of automatic renewal.
    **Value**: **true**: automatic payment. Fees are automatically deducted from the account balance. **false**: default value. Orders are submitted but not paid. [Pay for the order by referring to [Paying Yearly/Monthly Product Orders](https://support.huaweicloud.com/intl/en-us/api-bpconsole/api_order_00030.html) or on the Huawei Cloud official website.] (tag:hws)
  --charge_info.is_auto_renew
    optional    boolean    body    **Parameter description**: whether to automatically renew the subscription, specified during yearly/monthly instance creation. The renewal period is the same as the original period, and the payment is automatically made during the renewal.
    **Options**:
    - **true**
    - **false** (default value)
  --charge_info.period_num
    optional    integer    body    **Parameter description**: number of periods for subscribing to an IoTDA instance. This parameter is valid and mandatory only when **charge_mode** is set to **prePaid**.
    **Value**: If **period_type** is set to **month**, the value ranges from 1 to 9. If **period_type** is set to **year**, the value ranges from 1 to 3.
  --charge_info.period_type
    optional    string    body    **Parameter description**: period type of the subscribed IoTDA instance. This parameter is valid and mandatory only when **charge_mode** is set to **prePaid**.
    **Options**:
    - **month**
    - **year**
  --charge_info.promotion_infos
    optional    string    body    **Parameter description**: promotion information.
  --description
    optional    string    body    **Parameter description**: description of an IoTDA instance.
    **Value**: The value can contain a maximum of 256 characters. Use only letters, digits, and special characters (_,.&-).
  --enterprise_project_id
    optional    string    body    **Parameter description**: enterprise project ID. If this parameter is set to a specific enterprise project ID or **0** (default enterprise project ID), the enterprise project feature is supported. You can obtain the value from Enterprise Project Management Service (EPS).
    **Value**: Enter up to 36 characters, including lowercase letters (a-f), digits, and hyphens (-).
  --flavor.size
    optional    integer    body    **Parameter description**: unit number of the standard IoTDA instances to create. For details, see [[Specifications](https://support.huaweicloud.com/intl/en-us/productdesc-iothub/iot_04_0014.html)](tag:hws_hk). This parameter is mandatory when **instance_type** is set to **standard**.
  --tags.[N].key
    optional    string    body    **Parameter description**: tag key. Use letters, digits, spaces, and special characters (_.:=+-@). No space is allowed at the beginning or end.
  --tags.[N].value
    optional    string    body    **Parameter description**: tag value, which can be an empty string or null. Use letters, digits, spaces, and special characters (_.:=+-@).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDM CreateInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDM CreateInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "additional_params": {
      "ciphering_algorithm": "COMMON_ALGORITHM",
      "port_info": {
        "app_amqps_port": 5671,
        "app_https_port": 443,
        "app_mqtts_port": 8883,
        "device_coap_port": 5683,
        "device_coaps_port": 5684,
        "device_https_port": 443,
        "device_mqtt_port": 1883,
        "device_mqtts_port": 8883
      },
      "security_group_id": "d22e47e9-cfad-4254-8a29-d2a56a07681d",
      "smn_topic_urn": "urn:smn:regionId:762bdb3251034f268af0e395c53ebcd:test_topic_v1",
      "subnet_id": "d22e47e9-cfad-4254-8a29-d2a56a076",
      "vpc_id": "d22e47e9-cfad-4254-8a29-d2a56a076811"
    },
    "charge_info": {
      "charge_mode": "prePaid",
      "is_auto_pay": "true",
      "is_auto_renew": "true",
      "period_num": 1,
      "period_type": "year",
      "promotion_infos": "string"
    },
    "description": "IoTDA instance for test.",
    "enterprise_project_id": "d22e47e9-cfad-4254-8a29-d2a56a07681d",
    "flavor": {
      "size": 1,
      "type": "iotda.standard.s1"
    },
    "instance_type": "standard",
    "name": "iotda_instance",
    "tags": [
      {
        "key": "PRO",
        "value": true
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
hcloud IoTDM CreateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instance_type
    string    **Parameter description**: instance type.
    **Options**:
    - **standard**
    - **enterprise**
  instance_id
    string    **Parameter description**: instance ID.
    **Value**: Enter up to 36 characters, including lowercase letters (a-f), digits, and hyphens (-).
  name
    string    **Parameter description**: instance name.
    **Value**: Enter 1 to 64 characters, including letters, digits, underscores (_), and hyphens (-).
  flavor.type
    string    **Parameter description**: specification name of the IoTDA instance to create. For details, see [[Specifications](https://support.huaweicloud.com/intl/en-us/productdesc-iothub/iot_04_0014.html)](tag:hws_hk).
  flavor.size
    integer    **Parameter description**: unit number of the standard IoTDA instances to create. For details, see [[Specifications](https://support.huaweicloud.com/intl/en-us/productdesc-iothub/iot_04_0014.html)](tag:hws_hk). This parameter is mandatory when **instance_type** is set to **standard**.
  status
    string    **Parameter description**: instance status.
    **Options**:
    - **CREATING**: The instance is being created.
    - **ACTIVE**: The instance is normal.
    - **FROZEN**: The instance is frozen.
    - **TRADING**: The instance is in a transaction.
    - **MODIFYING**: The instance class is being changed.
    - **MODIFY_FAILED**: The instance modification failed.
    - **FAILED**: The instance fails to be created.
  charge_info.charge_mode
    string    **Parameter description**: payment mode of the instance.
    **Options**:
    - **prePaid**: yearly/monthly
    - **postPaid**: pay-per-use
  charge_info.period_type
    string    **Parameter description**: period type of the subscribed IoTDA instance. This parameter is valid and mandatory only when **charge_mode** is set to **prePaid**.
    **Options**:
    - **month**
    - **year**
  charge_info.period_num
    integer    **Parameter description**: number of periods for subscribing to an IoTDA instance. This parameter is valid and mandatory only when **charge_mode** is set to **prePaid**.
    **Value**: If **period_type** is set to **month**, the value ranges from 1 to 9. If **period_type** is set to **year**, the value ranges from 1 to 3.
  charge_info.is_auto_renew
    boolean    **Parameter description**: whether to automatically renew the subscription, specified during yearly/monthly instance creation. The renewal period is the same as the original period, and the payment is automatically made during the renewal.
    **Options**:
    - **true**
    - **false** (default value)
  charge_info.is_auto_pay
    boolean    **Parameter description**: whether to automatically pay from the customer's account. This parameter can be specified when a yearly/monthly instance is created. This parameter does not affect the payment mode of automatic renewal.
    **Value**: **true**: automatic payment. Fees are automatically deducted from the account balance. **false**: default value. Orders are submitted but not paid. [Pay for the order by referring to [Paying Yearly/Monthly Product Orders](https://support.huaweicloud.com/intl/en-us/api-bpconsole/api_order_00030.html) or on the Huawei Cloud official website.] (tag:hws)
  charge_info.promotion_infos
    string    **Parameter description**: promotion information.
  description
    string    **Parameter description**: description of an IoTDA instance.
    **Value**: The value can contain a maximum of 256 characters. Use only letters, digits, spaces, and special characters (_,.&-).
  enterprise_project_id
    string    **Parameter description**: enterprise project ID.
  tags.[N].key
    string    **Parameter description**: tag key. Use letters, digits, spaces, and special characters (_.:=+-@). No space is allowed at the beginning or end.
  tags.[N].value
    string    **Parameter description**: tag value, which can be an empty string or null. Use letters, digits, spaces, and special characters (_.:=+-@).
  order_id
    string    **Parameter description**: order ID. This parameter is returned when a yearly/monthly instance is created. For details about how to check the order details, see [[Querying Order Details](https://support.huaweicloud.com/intl/en-us/api-bpconsole/en-us_topic_0075746564.html)]. (tag:hws)
  additional_params.vpc_id
    string    **Parameter description**: VPC ID of the instance of the enterprise edition.
  additional_params.subnet_id
    string    **Parameter description**: subnet ID of the instance of the enterprise edition.
  additional_params.security_group_id
    string    **Parameter description**: security group ID of the instance of the enterprise edition. Ensure that port 22 (Linux SSH login), port 3389 (Windows remote login), and ICMP (Ping) have been enabled for the selected security group.
  additional_params.smn_topic_urn
    string    **Parameter description**: SMN topic URN. When an instance of the enterprise edition is successfully created, the platform sends notifications through this topic.
  additional_params.ciphering_algorithm
    string    **Parameter description**: encryption algorithm supported by the instance.
    **Options**:
    - **COMMON_ALGORITHM**: common encryption algorithm (international cryptographic algorithms such as RSA and SHA-256)
    - **SM_ALGORITHM**: SM series commercial encryption algorithms (Chinese cryptographic algorithms such as SM2, SM3, and SM4)
  additional_params.port_info.app_https_port
    integer    **Parameter description**: HTTPS port for application access. The default value is **443**.
  additional_params.port_info.app_amqps_port
    integer    **Parameter description**: AMQP port for application access. The default value is **5671**.
  additional_params.port_info.app_mqtts_port
    integer    **Parameter description**: MQTTS port for application access. The default value is **8883**.
  additional_params.port_info.device_coap_port
    integer    **Parameter description**: CoAP port for device access. The default value is **5683**.
  additional_params.port_info.device_coaps_port
    integer    **Parameter description**: CoAPS port for device access. The default value is **5684**.
  additional_params.port_info.device_mqtt_port
    integer    **Parameter description**: MQTT port for device access. The default value is **1883**.
  additional_params.port_info.device_mqtts_port
    integer    **Parameter description**: MQTTS port for device access. The default value is **8883**.
  additional_params.port_info.device_https_port
    integer    **Parameter description**: HTTPS port for device access. The default value is **443**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "additional_params": null,
  "charge_info": {
    "charge_mode": "prePaid",
    "is_auto_pay": false,
    "is_auto_renew": true,
    "period_num": 1,
    "period_type": "year"
  },
  "description": "IoTDA instance for production.",
  "enterprise_project_id": "d22e47e9-cfad-4254-8a29-d2a56a07681d",
  "flavor": {
    "size": 2,
    "type": "iotda.standard.s2"
  },
  "instance_id": "8561675c-d8a3-4956-9884-9cf9cbdd3134",
  "instance_type": "standard",
  "order_id": "CS22121614500ABCD",
  "status": "CREATING",
  "tags": [
    {
      "key": "testTagName",
      "value": "testTagValue"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
