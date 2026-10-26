# ShowAsyncDeviceCommand

This API is used to query a command with a specific ID.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/devices/{{device_id}}/async-commands/{{command_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. Unique identifier of each instance in the physical multi-tenant scenario. Mandatory for professional editions and recommended in other cases. Log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID. For details, see [[Viewing Instance Details](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0079.html#section1)](tag:hws_hk).
  --Sp-Auth-Token
    optional    string    header    **Parameter description**: SP user token. Obtain it by calling the IoBPS service.
  --Stage-Auth-Token
    optional    string    header    **Parameter description**: Stage user token, which is provided only for the IoT Stage service.
  --command_id
    required    string    path    **Parameter description**: command ID, which uniquely identifies a message. The value of this parameter is allocated by the platform during command delivery.
    **Value**: The value can contain a maximum of 100 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --device_id
    required    string    path    **Parameter description**: ID of the device to which the command is delivered. The ID is unique and is allocated by the platform during device registration.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA ShowAsyncDeviceCommand --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA ShowAsyncDeviceCommand --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "command_id": "value",
    "device_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA ShowAsyncDeviceCommand --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  device_id
    string    Unique device ID, which is allocated by the platform during device registration.
  command_id
    string    Device command ID, which is unique and is allocated by the platform during command delivery.
  service_id
    string    ID of the device service that the device command belongs to, which is defined in the product model associated with the device.
  command_name
    string    Command name, which is defined in the product model associated with the device.
  paras
    object    Command executed by the device. The command is in JSON format (key-value pairs). If **service_id** is specified, each key is a **paraName** in commands in the product model. If **service_id** is left empty, custom command format is used. **{"value":"1"}** is an example device command. The specific format depends on the application and device.
  expire_time
    integer    Duration for the platform to cache commands, in seconds.
  status
    string    Command status.
    **PENDING**: The command is not delivered and is cached on the platform.
    **EXPIRED**: The command has expired, that is, the cache time exceeds the value of **expire_time**.
    **SENT**: The command is being delivered.
    **DELIVERED**: The command has been delivered.
    **SUCCESSFUL**: The command has been executed.
    **FAILED**: The command fails to be executed.
    **TIMEOUT**: After a command is delivered, no response is received from the device or the response times out.
  result
    object    Detailed command execution result, which is returned by the device in JSON format.
  created_time
    string    UTC time when the command was created. The value is in the format of yyyyMMdd'T'HHmmss'Z'.
  sent_time
    string    UTC time when the platform sent the command. If the command was sent immediately, the value was the same as the command creation time. If the command had been cached, the value was the time when the command was actually sent. The value is in the format of yyyyMMdd'T'HHmmss'Z'.
  delivered_time
    string    UTC time when the device received the command. The value is in the format of yyyyMMdd'T'HHmmss'Z'.
  send_strategy
    string    Delivery policy. **immediately** indicates that the command is delivered immediately. **delay** indicates that the command is cached and delivered when the device reports data or goes online.
  response_time
    string    UTC time when the device responded to the command. The value is in the format of yyyyMMdd'T'HHmmss'Z'.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "command_id": "b1224afb-e9f0-4916-8220-b6bab568e888",
  "command_name": "ON_OFF",
  "created_time": "20151212T121212Z",
  "delivered_time": "20151212T121212Z",
  "device_id": "c1224afb-e9f0-4916-8220-b6bab568e888",
  "expire_time": 0,
  "paras": {
    "value": "ON"
  },
  "response_time": "20151212T131312Z",
  "result": {
    "code": 200
  },
  "send_strategy": "immediately",
  "sent_time": "20151212T121212Z",
  "service_id": "Switch",
  "status": "DELIVERED"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
