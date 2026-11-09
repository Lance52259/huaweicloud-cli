# UpdateDeviceShadowDesiredData

This API is used by an application to configure properties in the desired section of a device shadow. When the device goes online or reports properties, the desired properties are delivered to the device.

Introduction:
A device shadow is a JSON file used to store and obtain device status.
- Each device has only one device shadow, which is uniquely identified by the device ID.
- A device shadow stores the properties (status) reported by a device and the properties (status) expected by an application.
- You can obtain and set the device properties through the device shadow, regardless of whether the device is online.
- After a device goes online or reports data, if the reported properties are different from the desired ones, the desired properties are delivered to the device. The desired properties can be delivered only when they have been defined in the product model and **method** is specified as **W**.
- This API can be used to configure desired shadow data of a single device. For details about how to configure desired shadow data of multiple devices, see [[Creating a Batch Task](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0045.html)](tag:hws)[[Creating a Batch Task](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0045.html)](tag:hws_hk).

Restrictions:
Keys in the device shadow JSON file cannot contain periods (.), dollar signs ($), and the null character (hexadecimal ASCII code 00). Otherwise, the device shadow file cannot be updated.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `PUT /v5/iot/{{project_id}}/devices/{{device_id}}/shadow`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. You can log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID.
  --device_id
    required    string    path    **Parameter description**: device ID, which uniquely identifies a device. The value of this parameter is specified during device registration or allocated by the platform. If the value is allocated by the platform, the value is in the format of *[product_id]*_*[node_id]*.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --shadow.[N].desired
    optional    object    body    **Parameter description**: desired properties in the device shadow. The data is JSON data and is in the format of key-value pairs. Each key is a parameter name of a property (**property_name**) in the product model. Only one-layer structure is supported, as shown in the example request. To delete all desired properties, leave the value empty (for example, **"desired":{}**). To delete a desired property, set the value of the property to **null** (for example, **{"temperature":null}**).
  --shadow.[N].service_id
    optional    string    body    **Parameter description**: device service ID, which is defined in the product model associated with the device.
  --shadow.[N].version
    optional    integer    body    **Parameter description**: version of the device shadow. When this parameter is carried, the platform will check whether the value is the same as the current shadow version. The initial value is **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA UpdateDeviceShadowDesiredData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA UpdateDeviceShadowDesiredData --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "shadow": [
      {
        "desired": {
          "temperature": "60"
        },
        "service_id": "WaterMeter",
        "version": 1
      }
    ]
  },
  "path": {
    "device_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA UpdateDeviceShadowDesiredData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  device_id
    string    Device ID, used to uniquely identify a device. The value of this parameter is specified during device registration or allocated by the platform. If the value is allocated by the platform, the value is in the format of *[product_id]*_*[node_id]*.
  shadow.[N].service_id
    string    Device service ID, which is defined in the product model associated with the device.
  shadow.[N].desired.properties
    object    Properties stored in the device shadow. The data is JSON data and is in the format of key-value pairs. Each key is a parameter name of a property (**property_name**) in the product model. Only one-layer structure is supported, as shown in the example.
    **Note**: Keys in the JSON file cannot contain periods (.), dollar signs ($), and the null character (hexadecimal ASCII code 00). Keys that contain these special characters will cause device shadow update failures.
  shadow.[N].desired.event_time
    string    Time when the event occurred. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  shadow.[N].reported.properties
    object    Properties stored in the device shadow. The data is JSON data and is in the format of key-value pairs. Each key is a parameter name of a property (**property_name**) in the product model. Only one-layer structure is supported, as shown in the example.
    **Note**: Keys in the JSON file cannot contain periods (.), dollar signs ($), and the null character (hexadecimal ASCII code 00). Keys that contain these special characters will cause device shadow update failures.
  shadow.[N].reported.event_time
    string    Time when the event occurred. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  shadow.[N].version
    integer    Version of the device shadow. When this parameter is carried, the platform will check whether the value is the same as the current shadow version. The initial value is **0**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "device_id": "40fe3542-f4cc-4b6a-98c3-61a49ba1acd4",
  "shadow": [
    {
      "desired": {
        "event_time": "20151212T121212Z",
        "properties": {
          "temperature": "60"
        }
      },
      "reported": {
        "event_time": "20151212T121212Z",
        "properties": {
          "temperature": "60"
        }
      },
      "service_id": "WaterMeter",
      "version": 1
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
