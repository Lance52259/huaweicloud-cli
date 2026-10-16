# ShowDeviceShadow

This API is used by an application to query the device shadow of a specific device, including the desired device properties (in the desired section) and the latest properties reported by the device (in the reported section).

Introduction:
A device shadow is a JSON file used to store and obtain device status.
- Each device has only one device shadow, which is uniquely identified by the device ID.
- A device shadow stores the properties (status) reported by a device and the properties (status) expected by an application.
- You can obtain and set the device properties through the device shadow, regardless of whether the device is online.
- After a device goes online or reports data, if the reported properties are different from the desired ones, the desired properties are delivered to the device. The desired properties can be delivered only when they have been defined in the product model and **method** is specified as **W**.

Restrictions:
Keys in the device shadow JSON file cannot contain periods (.), dollar signs ($), and the null character (hexadecimal ASCII code 00). Otherwise, the device shadow file cannot be updated.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/devices/{{device_id}}/shadow`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. You can log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID.
  --device_id
    required    string    path    **Parameter description**: device ID, which uniquely identifies a device. The value of this parameter is specified during device registration or allocated by the platform. If the value is allocated by the platform, the value is in the format of *[product_id]*_*[node_id]*.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
```

## Examples

```bash
hcloud IoTDA ShowDeviceShadow --cli-profile=profileName --project_id=value --device_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
