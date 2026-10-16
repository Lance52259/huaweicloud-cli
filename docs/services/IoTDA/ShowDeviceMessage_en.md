# ShowDeviceMessage

This API is used by an application to query a message with a specified ID delivered by the platform to a device.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/devices/{{device_id}}/messages/{{message_id}}`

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
    required    string    path    **Parameter description**: ID of the device to which the message is delivered. The ID is unique and is allocated by the platform during device registration.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --message_id
    required    string    path    **Parameter description**: ID of the delivered message. The ID is unique and is allocated by the platform during message delivery.
    **Value**: The value can contain a maximum of 100 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
```

## Examples

```bash
hcloud IoTDA ShowDeviceMessage --cli-profile=profileName --project_id=value --device_id=value --message_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  message_id
    string    Device message ID, which is unique and is allocated by the platform during message delivery.
  name
    string    Message name specified during device message delivery.
  message
    object    Message content.
  encoding
    string    Encoding format for the message content. Possible options are **none** and **base64**. The default value is **none**. **base64** supports only transparent transmission.
  payload_format
    string    Valid payload format. This parameter is valid when **encoding** is **none**. Possible options are **standard** and **raw**. The default value is **standard**, indicating that the message content is encapsulated in the standard format. **raw** indicates that the message content is directly delivered.
  topic
    string    Message topic.
  properties.correlation_data
    string    **Parameter description**: data in the request and response modes of MQTT 5.0. This parameter is optional. You can use this parameter to configure data in the request and response modes of MQTT.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  properties.response_topic
    string    **Parameter description**: response topic in the request and response modes of MQTT 5.0. This parameter is optional. You can use this parameter to configure the response topic in the request and response modes of MQTT.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, and special characters (_-?=$#+/) are allowed.
  properties.user_properties.[N].prop_key
    string    **Parameter description**: key of the custom property.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  properties.user_properties.[N].prop_value
    string    **Parameter description**: value of the custom property.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and question marks (?) are allowed. '#().,& %@!-.
  status
    string    Message status, including **PENDING**, **DELIVERED**, **FAILED**, and **TIMEOUT**. **PENDING**: The message is cached and delivered after the device goes online. **DELIVERED**: The message is sent successfully. **FAILED**: The message fails to be sent. **TIMEOUT**: If a message is not delivered to the device within the default period (one day), the platform sets the message status to **TIMEOUT**.
  error_info.error_code
    string    **Parameter description**: error code, including **IOTDA.014016** and **IOTDA.014112**. **IOTDA.014016** indicates that the device is offline. **IOTDA.014112** indicates that the device does not subscribe to any topic.
  error_info.error_msg
    string    ** Parameter description**: error message. The device is offline or does not subscribe to any topic.
  created_time
    string    UTC time when the message was created. The value is in the format of yyyyMMdd'T'HHmmss'Z'.
  finished_time
    string    UTC time when the message was delivered to the device or timed out. The value is in the format of yyyyMMdd'T'HHmmss'Z'.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_time": "20151212T121212Z",
  "finished_time": "20151212T121212Z",
  "message": "string",
  "message_id": "b1224afb-e9f0-4916-8220-b6bab568e888",
  "name": "message_name",
  "status": "PENDING",
  "topic": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
