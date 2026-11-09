# UpdateInstance

Modifying IoTDA instance information.

- Service: IoTDM (IoTDM)
- API Version: v5
- Request: `PUT /v5/iot/{{project_id}}/iotda-instances/{{instance_id}}`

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
  --access_info.access_type
    optional    string    body    **Parameter description**: access address type. For example, if HTTPS is used for application access, the value is **APP_HTTPS**. If MQTT is used for device access, the value is **DEVICE_MQTT**.
    **Options**:
    - **APP_HTTPS**: HTTPS for application access
    - **APP_AMQP**: AMQP for application access
    - **APP_MQTT**: MQTT for application access
    - **DEVICE_COAP**: CoAP for device access
    - **DEVICE_MQTT**: MQTT for device access
    - **DEVICE_HTTPS**: HTTPS for device access
  --access_info.domain_name
    optional    string    body    **Parameter description**: access domain name. If the domain name needs to be updated, this parameter is carried.
  --access_info.ip_whitelist.allow_list.[N].address
    optional    string    body    **Parameter description**: whitelist IP address.
  --access_info.ip_whitelist.allow_list.[N].description
    optional    string    body    **Parameter description**: description.
  --access_info.ip_whitelist.enable
    optional    boolean    body    **Parameter description**: whether to enable the IP address whitelist access control.
  --access_info.public_addresses_enable
    optional    boolean    body    **Parameter description**: Whether to configure the public network access address. Constraints: Public addresses with **access_type** values **APP_HTTPS**, **APP_AMQP**, and **APP_MQTT** are bound or unbound simultaneously. Similarly, addresses with **access_type** **DEVICE_MQTT** and **DEVICE_HTTPS** are bound or unbound together.
    **Range**:
    - **true**: Configures a public network access address, which is automatically allocated by the platform.
    - **false**: Unbinds the public network access address without deleting the public address. Rebinding restores the original public address.
  --description
    optional    string    body    **Parameter description**: description of an IoTDA instance.
    **Value**: The value can contain a maximum of 256 characters. Use only letters, digits, and special characters (_,.&-).
  --forwarding_info.enable_snat
    optional    boolean    body    **Parameter description**: whether to enable the SNAT configuration. After SNAT is enabled for an enterprise instance, the instance can communicate externally over public networks.
    SNAT can be configured only for enterprise instances. After SNAT is enabled, it cannot be disabled.
    **Options**:
    - **true**
  --name
    optional    string    body    **Parameter description**: instance name.
    **Value**: Enter 1 to 64 characters, including letters, digits, underscores (_), and hyphens (-).
  --operate_window.end_time
    optional    string    body    **Parameter description**: end time of the change time window. The value is UTC time in HH:mm format.
  --operate_window.start_time
    optional    string    body    **Parameter description**: start time of the change time window. The value is UTC time in HH:mm format.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDM UpdateInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDM UpdateInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "access_info": {
      "access_type": "string",
      "domain_name": "domain",
      "ip_whitelist": {
        "allow_list": [
          {
            "address": "127.0.0.1",
            "description": "description"
          }
        ],
        "enable": "false"
      },
      "public_addresses_enable": true
    },
    "description": "IoTDA instance for test.",
    "forwarding_info": {
      "enable_snat": "false"
    },
    "name": "iotda_instance",
    "operate_window": {
      "end_time": "22:00",
      "start_time": "18:00"
    }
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
hcloud IoTDM UpdateInstance --cli-profile=profileName --cli-jsonInput=request.json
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
  charge_mode
    string    **Parameter description**: payment mode of the instance.
    **Options**:
    - **prePaid**: yearly/monthly
    - **postPaid**: pay-per-use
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
  region_id
    string    **Parameter description**: region to which the instance belongs.
  description
    string    **Parameter description**: description of an IoTDA instance.
    **Value**: The value can contain a maximum of 256 characters. Use only letters, digits, spaces, and special characters (_,.&-).
  access_infos.[N].type
    string    **Parameter description**: access address type. For example, if HTTPS is used for application access, the value is **APP_HTTPS**. If MQTT is used for device access, the value is **DEVICE_MQTT**.
    **Options**:
    - **APP_HTTPS**: HTTPS for application access
    - **APP_AMQP**: AMQP for application access
    - **APP_MQTT**: MQTT for application access
    - **DEVICE_COAP**: CoAP for device access
    - **DEVICE_MQTT**: MQTT for device access
    - **DEVICE_HTTPS**: HTTPS for device access
  access_infos.[N].port
    integer    **Parameter description**: secure access port of the application or device of the instance.
  access_infos.[N].non_tls_port
    integer    **Parameter description**: non-secure access port of the application or device of the instance. If null is returned, the access address of this type does not support non-secure port access.
  access_infos.[N].websocket_port
    integer    **Parameter description**: WebSocket-based MQTT access port. If null is returned, the access address of this type does not support WebSocket port access.
  access_infos.[N].domain_name
    string    **Parameter description**: access domain name of the instance.
  access_infos.[N].private_addresses.[N]
    array<string>    **Parameter description**: private network access address list of the instance.
  access_infos.[N].public_address.[N]
    array<string>    **Parameter description**: public access address of the instance.
  access_infos.[N].ipv6_address.[N]
    array<string>    **Parameter description**: IPv6 access address list of the instance.
  access_infos.[N].ip_whitelist.enable
    boolean    **Parameter description**: whether to enable the IP address whitelist access control.
  access_infos.[N].ip_whitelist.allow_list.[N].address
    string    **Parameter description**: whitelist IP address.
  access_infos.[N].ip_whitelist.allow_list.[N].description
    string    **Parameter description**: description.
  create_time
    string    **Parameter description**: time when the instance is created. Example: 2023-01-28T06:57:52Z.
  update_time
    string    **Parameter description**: last update time of the instance. Example: 2023-01-28T06:57:52Z.
  enterprise_project_id
    string    **Parameter description**: enterprise project ID.
  tags.[N].key
    string    **Parameter description**: tag key. Use letters, digits, spaces, and special characters (_.:=+-@). No space is allowed at the beginning or end.
  tags.[N].value
    string    **Parameter description**: tag value, which can be an empty string or null. Use letters, digits, spaces, and special characters (_.:=+-@).
  order_id
    string    **Parameter description**: order ID. This parameter is returned only for yearly/monthly instances. For details about how to check the order details, see [[Querying Order Details](https://support.huaweicloud.com/intl/en-us/api-bpconsole/en-us_topic_0075746564.html)]. (tag:hws)
  operate_window.start_time
    string    **Parameter description**: start time of the change time window. The value is UTC time in HH:mm format.
  operate_window.end_time
    string    **Parameter description**: end time of the change time window. The value is UTC time in HH:mm format.
  additional_params.vpc_id
    string    **Parameter description**: VPC ID of the instance of the enterprise edition.
  additional_params.subnet_id
    string    **Parameter description**: subnet ID of the instance of the enterprise edition.
  additional_params.security_group_id
    string    **Parameter description**: security group ID of the instance of the enterprise edition.
  additional_params.ciphering_algorithm
    string    **Parameter description**: encryption algorithm supported by the instance.
    **Options**:
    - **COMMON_ALGORITHM**: common encryption algorithm (international cryptographic algorithms such as RSA and SHA-256)
    - **SM_ALGORITHM**: SM series commercial encryption algorithms (Chinese cryptographic algorithms such as SM2, SM3, and SM4)
  additional_params.forwarding_info.eip
    string    **Parameter description**: EIP bound to the NAT gateway.
  additional_params.forwarding_info.enable_snat
    boolean    **Parameter description**: whether to enable the SNAT configuration.
    **Options**:
    - **true**
    - **false**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_infos": [
    {
      "domain_name": "example.myhuaweicloud.com",
      "ip_whitelist": null,
      "ipv6_address": [],
      "non_tls_port": null,
      "port": 5671,
      "public_address": [],
      "type": "APP_AMQP",
      "websocket_port": null
    },
    {
      "domain_name": "example1.myhuaweicloud.com",
      "ip_whitelist": null,
      "ipv6_address": [],
      "non_tls_port": null,
      "port": 443,
      "public_address": [],
      "type": "APP_HTTPS",
      "websocket_port": null
    },
    {
      "domain_name": "example2.myhuaweicloud.com",
      "ip_whitelist": null,
      "ipv6_address": [],
      "non_tls_port": 1883,
      "port": 8883,
      "public_address": [],
      "type": "DEVICE_MQTT",
      "websocket_port": 443
    },
    {
      "domain_name": "example3.myhuaweicloud.com",
      "ip_whitelist": null,
      "ipv6_address": [],
      "non_tls_port": 5683,
      "port": 5684,
      "public_address": [],
      "type": "DEVICE_COAP",
      "websocket_port": null
    }
  ],
  "additional_params": null,
  "charge_mode": "prePaid",
  "create_time": "2023-01-28T06:57:52Z",
  "description": "IoTDA instance for production.",
  "enterprise_project_id": "d22e47e9-cfad-4254-8a29-d2a56a07681d",
  "flavor": {
    "size": 1,
    "type": "iotda.standard.s1"
  },
  "instance_id": "8561675c-d8a3-4956-9884-9cf9cbdd3134",
  "instance_type": "standard",
  "name": "iotda_instance",
  "operate_window": {
    "end_time": "24:00",
    "start_time": "22:00"
  },
  "order_id": "CS22121614500ABCD",
  "region_id": "cn-north-4",
  "status": "ACTIVE",
  "tags": [
    {
      "key": "testTagName",
      "value": "testTagValue"
    }
  ],
  "update_time": "2023-01-28T06:58:52Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
