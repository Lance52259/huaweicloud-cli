# AddDevice

This API is used by an application to create a device on the IoT platform. Only the created device can connect to the IoT platform.

- You can specify the **gateway_id** parameter to create a device under a parent device. Currently, up to two levels of child devices are supported.
- This API supports initial device configuration. The API reads the product details provided in the **product_id** parameter in the request. If the default value of a product property is defined, the default value is written to the device shadow.
- You can also use the **shadow** parameter to specify the initial configuration for the device. After the initial configuration is specified, the system compares the property values specified by **service_id** and the desired section with the default values of the corresponding properties in the product. If they are different, the property values specified by the **shadow** parameter are written to the device shadow.
- This API can be used to create a single device. For details about how to register devices in batches, see [[Creating a Batch Task](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0045.html)](tag:hws)[[Creating a Batch Task](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0045.html)](tag:hws_hk).

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/devices`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. You can log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID.
  --node_id
    required    string    body    **Parameter description**: device identifier. This parameter is set to the IMEI, MAC address, or serial number.
    The device identifier contains 1 to 64 characters, including letters, digits, hyphens (-), and underscores (_).
    Note: Information cannot be modified once it is hardcoded to NB-IoT modules. Therefore, the node ID of an NB-IoT device must be globally unique.
    **Value**: The value can contain a maximum of 64 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed. You are advised to use at least 4 characters.
  --product_id
    required    string    body    **Parameter description**: unique ID of the product associated with the device. The value is allocated by the platform after the product is created. For details, see [Creating a Product](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0050.html).
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --app_id
    optional    string    body    **Parameter description**: resource space ID. This parameter is optional. If you have multiple resource spaces, you can use this parameter to specify the resource space to which the device to create will belong. If this parameter is not specified, the device to create will belong to the [default resource space](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0006.html#section0).
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --auth_info.auth_type
    optional    string    body    **Parameter description**: authentication type. If **auth_type** is not specified, the secret authentication is used.
    **Options**:
    - **SECRET**: The secret authentication is used.
    - **CERTIFICATES**: The certificate authentication is used.
  --auth_info.fingerprint
    optional    string    body    **Parameter description**: certificate fingerprint. This parameter is mandatory when **auth_type** is set to **CERTIFICATES**. If this parameter is not specified during device registration, the certificate fingerprint used during the first device access is used.
    **Value**: The value is a string of 40 or 64 hexadecimal characters.
  --auth_info.secret
    optional    string    body    **Parameter description**: device secret. This parameter is mandatory when **auth_type** is set to **SECRET**. Note: Due to protocol restrictions, NB-IoT device secrets must be hexadecimal values. This parameter is not returned when you query a device list.
    **Value**: The value can contain 8 to 32 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --auth_info.secure_access
    optional    boolean    body    **Parameter description**: whether the device is connected to the platform using a secure protocol.
    **Options**:
    - **true**: The device is connected to the platform using a secure protocol.
    - **false**: The device is connected to the platform using an insecure protocol. Devices connected to the platform using insecure protocols may be spoofed. You are advised not to use this value.
  --auth_info.timeout
    optional    integer    body    **Parameter description**: validity period for device access, in seconds. The default value is **0**.
    If the device has not been connected to the IoT platform and activated within the validity period, the IoT platform deletes the registration information of the device. If this parameter is set to **0** (recommended), the platform does not delete the device registration information.
    Note: This parameter is returned only when **timeout** is modified in the device registration or modification API.
  --description
    optional    string    body    **Parameter description**: device description.
    **Value**: The value can contain a maximum of 2048 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  --device_id
    optional    string    body    **Parameter description**: device ID, which uniquely identifies a device. If this parameter is carried, the platform will use the parameter value as the device ID. Otherwise, the platform will allocate a device ID, which is in the format of *[product_id]*_*[node_id]*.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed. You are advised to use at least 4 characters.
  --device_name
    optional    string    body    **Parameter description**: device name.
    **Value**: The value can contain a maximum of 256 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed. You are advised to use at least 4 characters.
  --extension_info
    optional    object    body    **Parameter description**: extended information, which can be customized. If this parameter is specified for a child device during device creation, the platform will notify the gateway of the extended information using the MQTT API for notifying a gateway of new child device connection. The maximum size of the value is 1 KB.
  --gateway_id
    optional    string    body    **Parameter description**: gateway ID, which is the device ID of the parent device. If this parameter is carried, a child device is created under the parent device, and the child device is not directly connected to the platform. In this case, the parent device must already exist on the platform. After the child device is created, the gateway ID of the child device is the value of this parameter. If this parameter is not carried, a device that is directly connected to the platform is created. After the device is created, **device_id** and **gateway_id** of the device are the same. Note: The platform supports up to two levels of child devices.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --shadow.[N].desired
    optional    object    body    **Parameter description**: initial device properties in JSON format. The data is in key-value pairs. Each key is a parameter name of a property (**property_name**) in the product model. Currently, only one-layer structure is supported, as shown in the example request. The property value is compared with the default value of the corresponding property of the product. If they are different, the property value set in this parameter is written to the device shadow. To delete the entire **desired** section, enter an empty object (for example, **"desired":{}**). To delete the desired value of a property, set the property value to **null** (for example, **{"temperature":null}**).
  --shadow.[N].service_id
    optional    string    body    **Parameter description**: device service ID, which is defined in the product model associated with the device.
    **Value**: The value can contain a maximum of 32 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA AddDevice --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA AddDevice --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
    "auth_info": {
      "auth_type": "SECRET",
      "fingerprint": "dc0f1016f495157344ac5f1296335cff725ef22f",
      "secret": "3b935a250c50dc2c6d481d048cefdc3c",
      "secure_access": true,
      "timeout": 0
    },
    "description": "watermeter device",
    "device_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
    "device_name": "dianadevice",
    "extension_info": {
      "aaa": "xxx",
      "bbb": 0
    },
    "gateway_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
    "node_id": "ABC123456789",
    "product_id": "b640f4c203b7910fc3cbd446ed437cbd",
    "shadow": [
      {
        "desired": {
          "temperature": "60"
        },
        "service_id": "WaterMeter"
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
hcloud IoTDA AddDevice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  app_id
    string    Resource space ID.
  app_name
    string    Resource space name.
  device_id
    string    Device ID, used to uniquely identify a device. The value of this parameter is specified during device registration or allocated by the platform. If the value is allocated by the platform, the value is in the format of *[product_id]*_*[node_id]*.
  node_id
    string    Device identifier. This parameter is set to the IMEI, MAC address, or serial number.
  gateway_id
    string    Gateway ID, which is the device ID of the parent device. The gateway ID is the same as the device ID if the device is a directly connected device. If the device is an indirectly connected device, the gateway ID is the device ID of the directly connected device with which it associates.
  device_name
    string    Device name.
  node_type
    string    Device node type.
    - **ENDPOINT**: an indirectly connected device.
    - **GATEWAY**: a directly connected device or gateway.
    - **UNKNOWN**: The device node type is unknown.
  description
    string    Device description.
  fw_version
    string    Firmware version of the device.
  sw_version
    string    Software version of the device.
  device_sdk_version
    string    Device SDK information.
  auth_info.auth_type
    string    **Parameter description**: authentication type. If **auth_type** is not specified, the secret authentication is used.
    **Options**:
    - **SECRET**: The secret authentication is used.
    - **CERTIFICATES**: The certificate authentication is used.
  auth_info.secret
    string    **Parameter description**: device secret. This parameter is mandatory when **auth_type** is set to **SECRET**. Note: Due to protocol restrictions, NB-IoT device secrets must be hexadecimal values. This parameter is not returned when you query a device list.
    **Value**: The value can contain 8 to 32 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  auth_info.secondary_secret
    string    **Parameter description**: device secret. This parameter is mandatory when **auth_type** is set to **SECRET**.
    Secondary secret used when the master secret fails to pass the authentication and does not take effect for devices connected through CoAP.
    Note: Due to protocol restrictions, NB-IoT device secrets must be hexadecimal values. This parameter is not returned when you query a device list.
    **Value**: The value can contain 8 to 32 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  auth_info.fingerprint
    string    **Parameter description**: certificate fingerprint. This parameter is mandatory when **auth_type** is set to **CERTIFICATES**. If this parameter is not specified during device registration, the certificate fingerprint used during the first device access is used.
    **Value**: The value is a string of 40 or 64 hexadecimal characters.
  auth_info.secondary_fingerprint
    string    **Parameter description**: certificate fingerprint. This parameter is mandatory when **auth_type** is set to **CERTIFICATES**.
    Secondary fingerprint used when the master fingerprint fails to pass the authentication.
    **Value**: The value is a string of 40 or 64 hexadecimal characters.
  auth_info.secure_access
    boolean    **Parameter description**: whether the device is connected to the platform using a secure protocol.
    **Options**:
    - **true**: The device is connected to the platform using a secure protocol.
    - **false**: The device is connected to the platform using an insecure protocol. Devices connected to the platform using insecure protocols may be spoofed. You are advised not to use this value.
  auth_info.timeout
    integer    **Parameter description**: validity period for device access, in seconds. The default value is **0**.
    If the device has not been connected to the IoT platform and activated within the validity period, the IoT platform deletes the registration information of the device. If this parameter is set to **0** (recommended), the platform does not delete the device registration information.
    Note: This parameter is returned only when **timeout** is modified in the device registration or modification API.
  product_id
    string    Unique ID of the product associated with the device.
  product_name
    string    Name of the product associated with the device.
  status
    string    Device status.
    - **ONLINE**: The device is online.
    - **OFFLINE**: The device is offline.
    - **ABNORMAL**: The device is abnormal.
    - **INACTIVE**: The device is not activated.
    - **FROZEN**: The device is frozen.
  create_time
    string    Time when the device was registered on the platform. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  connection_status_update_time
    string    Time of the last device connection status change. Such statuses include **ONLINE**, **OFFLINE**, and **ABNORMAL**. The value is in the format of yyyy-MM-dd'T'HH:mm:ss.SSS'Z', for example, 2015-12-12T12:12:122Z.
  active_time
    string    Time when a device was activated. The value is in the format of yyyy-MM-dd'T'HH:mm:ss.SSS'Z', for example, 2015-12-12T12:12:122Z.
  tags.[N].tag_key
    string    **Parameter description**: tag key, which is unique for a resource. If the specified key already exists, the value of the existing tag is overwritten. If the specified key does not exist, a new tag is added.
    **Value**: The value can contain a maximum of 64 characters. Only letters, digits, underscores (_), periods (.), and hyphens (-) are allowed.
  tags.[N].tag_value
    string    **Parameter description**: tag value.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), periods (.), and hyphens (-) are allowed.
  modules.[N].module_name
    string    module name
  modules.[N].module_version
    string    module version
  extension_info
    object    Extended device information, which can be customized. If this parameter is specified for a child device during device creation, the platform will notify the gateway of the extended information using the MQTT API for notifying a gateway of new child device connection.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "app_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
  "app_name": "testAPP01",
  "auth_info": {
    "auth_type": "SECRET",
    "fingerprint": "dc0f1016f495157344ac5f1296335cff725ef22f",
    "secret": "3b935a250c50dc2c6d481d048cefdc3c",
    "secure_access": true,
    "timeout": 0
  },
  "create_time": "20190303T081011Z",
  "description": "watermeter device",
  "device_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
  "device_name": "dianadevice",
  "extension_info": {
    "aaa": "xxx",
    "bbb": 0
  },
  "fw_version": "1.1.0",
  "gateway_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
  "node_id": "ABC123456789",
  "node_type": "ENDPOINT",
  "product_id": "b640f4c203b7910fc3cbd446ed437cbd",
  "product_name": "Thermometer",
  "status": "INACTIVE",
  "sw_version": "1.1.0",
  "tags": [
    {
      "tag_key": "testTagName",
      "tag_value": "testTagValue"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
