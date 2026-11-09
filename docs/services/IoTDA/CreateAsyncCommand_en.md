# CreateAsyncCommand

A product model defines commands that the IoT platform can deliver to devices. An application can call this API to deliver asynchronous commands to a specific device to control the device. The platform delivers commands to the device and asynchronously returns the command execution result to the application. The command execution result supports data forwarding. After the application calls the API for creating a rule triggering condition (**resource** is set to **device.command.status** and **event** to **update**) and the API for creating a rule action and activates a rule, the platform pushes the result to the server specified by the rule when the command status changes. The server can be a user-defined HTTP server, AMQP server, or Huawei Cloud storage server. For details, see [[Pushing a Device Command Status Change Notification](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_01212.html)](tag:hws)[[Pushing a Device Command Status Change Notification](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_01212.html)](tag:hws_hk).
Notes:
- This API is used only to deliver commands asynchronously to NB-IoT devices.
- This API supports asynchronous command delivery to a single device. For details about how to deliver commands to multiple devices asynchronously, see [[Creating a Batch Task](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0045.html)](tag:hws)[[Creating a Batch Task](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0045.html)](tag:hws_hk).

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/devices/{{device_id}}/async-commands`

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
  --device_id
    required    string    path    **Parameter description**: ID of the device to which the command is delivered. The ID is unique and is allocated by the platform during device registration.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --paras
    required    object    body    **Parameter description**: command executed by the device. The command is in JSON format (key-value pairs). If **service_id** is specified, each key is a **paraName** in commands in the product model. If **service_id** is left empty, custom command format is used. **{"value":"1"}** is an example device command. The specific format depends on the application and device. The maximum size of the value is 32 KB.
  --send_strategy
    required    string    body    **Parameter description**: delivery policy. By default, commands are cached and then delivered.
    **Options**:
    - **immediately**: The command is delivered immediately. In this case, **expire_time** is invalid.
    - **delay**: The command is cached and delivered after the device reports data or goes online. If **expire_time** is set to **0** or not specified, the command is cached for 24 hours by default.
  --command_name
    optional    string    body    **Parameter description**: command name, which is defined in the product model associated with the device. This parameter is mandatory if the device requires codecs to parse commands.
    **Value**: The value can contain a maximum of 128 characters.
  --expire_time
    optional    integer    body    **Parameter description**: duration for the platform to cache commands. The unit is second. The platform can cache up to 20 messages (that is, up to 20 commands in the **PENDING** state). This parameter is valid only when **send_strategy** is set to **delay**. By default, commands are cached for 24 hours and can be cached for up to 2 days.
  --service_id
    optional    string    body    **Parameter description**: ID of the device service that the device command belongs to, which is defined in the product model associated with the device. This parameter is mandatory if the device requires codecs to parse commands.
    **Value**: The value can contain a maximum of 64 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA CreateAsyncCommand --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA CreateAsyncCommand --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "command_name": "ON_OFF",
    "expire_time": 0,
    "paras": {
      "value": "ON"
    },
    "send_strategy": "immediately",
    "service_id": "Switch"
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
hcloud IoTDA CreateAsyncCommand --cli-profile=profileName --cli-jsonInput=request.json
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
    string    Device command status. If the command is cached, **PENDING** is returned. If the command is delivered to the device, **SENT** is returned.
  created_time
    string    UTC time when the command was created. The value is in the format of yyyyMMdd'T'HHmmss'Z'.
  send_strategy
    string    Delivery policy. **immediately** indicates that the command is delivered immediately. **delay** indicates that the command is cached and delivered when the device reports data or goes online.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "command_id": "b1224afb-e9f0-4916-8220-b6bab568e888",
  "command_name": "ON_OFF",
  "created_time": "20151212T121212Z",
  "device_id": "c1224afb-e9f0-4916-8220-b6bab568e888",
  "expire_time": 0,
  "paras": {
    "value": "ON"
  },
  "send_strategy": "immediately",
  "service_id": "Switch",
  "status": "SENT"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
