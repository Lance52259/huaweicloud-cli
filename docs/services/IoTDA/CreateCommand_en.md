# CreateCommand

A product model defines commands that the IoT platform can deliver to devices. An application can call this API to deliver commands to a specific device to control the device synchronously. The platform synchronously sends commands to the device and returns the command execution result to the application. If the device does not respond, the platform returns a timeout message to the application. The timeout interval is 20 seconds. If the command delivery takes more than 20 seconds, use the API [[Delivering a Message to a Device](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0059.html)](tag:hws)[[Delivering a Message to a Device](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0059.html)](tag:hws_hk).
Notes:
- The API can only be used to deliver commands to MQTT devices but not NB-IoT devices.
- This API supports synchronous command delivery to a single device. For details about how to deliver commands to multiple devices synchronously, see [[Creating a Batch Task](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0045.html)](tag:hws)[[Creating a Batch Task](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0045.html)](tag:hws_hk).

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/devices/{{device_id}}/commands`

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
    required    string    path    **Parameter description**: ID of the device to which the message is delivered. The ID is unique and is allocated by the platform during device registration.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --paras
    required    object    body    **Parameter description**: command that will be executed. The command is in JSON format (key-value pairs). If **service_id** is specified, each key is a **paraName** in commands in the product model. If **service_id** is left empty, custom command format is used. **{"value":"1"}** is an example device command. The specific format depends on the application and device. This parameter supports only the JSON format and does not support character strings.
  --command_name
    optional    string    body    **Parameter description**: command name, which is defined in the product model associated with the device.
    **Value**: The value can contain a maximum of 128 characters.
  --service_id
    optional    string    body    **Parameter description**: ID of the device service that the device command belongs to, which is defined in the product model associated with the device.
    **Value**: The value can contain a maximum of 64 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA CreateCommand --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA CreateCommand --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "command_name": "ON_OFF",
    "paras": {
      "value": "ON"
    },
    "service_id": "b1224afb-e9f0-4916-8220-b6bab568e888"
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
hcloud IoTDA CreateCommand --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  command_id
    string    Device command ID, which is unique and is allocated by the platform during command delivery.
  response
    object    Command execution result reported by the device. The value is in JSON format. The specific format depends on the application and device.
  error_code
    string    Error code of command execution exceptions.
  error_msg
    string    Error message of command execution exceptions.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "command_id": "b1224afb-e9f0-4916-8220-b6bab568e888",
  "response": {
    "paras": {
      "result": "success"
    },
    "response_name": "COMMAND_RESPONSE",
    "result_code": 0
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
