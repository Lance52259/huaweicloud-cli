# UpdateProperties

A product model defines properties that the platform can deliver to devices. This API is used by an application to deliver properties to a specific device. The platform sends the properties to the device in synchronous mode and returns the execution result synchronously to the application.
This API can only be used for MQTT devices. NB-IoT devices are not supported.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `PUT /v5/iot/{{project_id}}/devices/{{device_id}}/properties`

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
    required    string    path    **Parameter description**: ID of the device to which the property is delivered. The ID is unique and is allocated by the platform during device registration.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --services
    optional    object    body    **Parameter description**: properties that will be modified. The value is in JSON format (key-value pairs). If **service_id** is specified, each key is a **paraName** of a property in the product model. If **service_id** is left empty, custom property format is used, for example, **[{"service_id": "Temperature","properties": {"value": 57}},{"service_id": "Battery","properties": {"level": 80}}]**. The specific format is determined by the application and device.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA UpdateProperties --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA UpdateProperties --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "services": [
      {
        "properties": {
          "value": 57
        },
        "service_id": "Temperature"
      },
      {
        "properties": {
          "level": 80
        },
        "service_id": "Battery"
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
hcloud IoTDA UpdateProperties --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    An ID that uniquely identifies a device property update request. It is unique and is allocated by the platform when delivering a command for device property update.
  response
    object    Property execution result reported by the device. The value is in JSON format. The specific format depends on the application and device.
  error_code
    string    Error code of property execution exceptions.
  error_msg
    string    Error message of property execution exceptions.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "b1224afb-e9f0-4916-8220-b6bab568e888",
  "response": {
    "result_code": 0,
    "result_desc": "success"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
