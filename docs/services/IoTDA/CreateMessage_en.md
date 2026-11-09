# CreateMessage

This API is used by an application to deliver a message to a device. After an application delivers a message to the platform, the platform returns a response to the application and then sends the message to the device. The response returned by the platform may not be the device receiving result. Call the API [[Pushing a Device Message Status Change Notification](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_01203.html)](tag:hws)[[Pushing a Device Message Status Change Notification](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_01203.html)](tag:hws_hk) for the platform to push the device receiving result to the application.
Notes:
- This API is only used to deliver messages to MQTT devices.
- This API supports message delivery to a single device. For details about how to deliver messages to multiple devices, see [[Creating a Batch Task](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0045.html)](tag:hws)[[Creating a Batch Task](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0045.html)](tag:hws_hk).

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/devices/{{device_id}}/messages`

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
  --message
    required    object    body    **Parameter description**: message content. String and JSON formats are supported.
  --encoding
    optional    string    body    **Parameter description**: encoding format for the message content. The default value is **none**.
    **Options**:
    - none 
    - base64
  --message_id
    optional    string    body    **Parameter description**: message ID, which is user-defined (UUID is recommended). The ID must be unique under a device. Otherwise, an error is returned.
    **Value**: The value can contain a maximum of 100 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --name
    optional    string    body    **Parameter description**: message name.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  --payload_format
    optional    string    body    **Parameter description**: valid payload format. This parameter is valid when the encoding format for the message content is **none**. The default value is **standard**, indicating that the message content is encapsulated in the standard format.
    **Options**:
    - standard 
    - raw: The message content is directly delivered as the payload.
  --properties.correlation_data
    optional    string    body    **Parameter description**: data in the request and response modes of MQTT 5.0. This parameter is optional. You can use this parameter to configure data in the request and response modes of MQTT.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --properties.response_topic
    optional    string    body    **Parameter description**: response topic in the request and response modes of MQTT 5.0. This parameter is optional. You can use this parameter to configure the response topic in the request and response modes of MQTT.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, and special characters (_-?=$#+/) are allowed.
  --properties.user_properties.[N].prop_key
    optional    string    body    **Parameter description**: key of the custom property.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --properties.user_properties.[N].prop_value
    optional    string    body    **Parameter description**: value of the custom property.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and question marks (?) are allowed. '#().,& %@!-.
  --topic
    optional    string    body    **Parameter description**: (optional) suffix of the custom topic through which the message is delivered to the device. This parameter is applicable only to MQTT devices. You can only enter topics configured on the tenant product page. Otherwise, the verification will fail. The prefix that the platform adds to a message topic is $oc/devices/*{device_id}*/user/. You can add a part to the prefix. For example, if you add **messageDown** to the prefix, the topic is $oc/devices/*{device_id}*/user/messageDown. Replace *device_id* with the actual gateway ID of the device. If you specify the topic, messages are delivered to the device through this topic. If you do not specify the topic, messages are delivered to the device through the default topic. The default topic is $oc/devices/*{device_id}*/sys/messages/down. Either this parameter or the **topic_full_name** parameter can be specified.
  --topic_full_name
    optional    string    body    **Parameter description**: (optional) name of the topic through which the message is delivered to the device. You can specify a custom topic. The platform does not check whether the topic is defined on the platform and transparently transmits the topic to the device. The device needs to subscribe to the specified topic first. Either this field or the **topic** parameter can be specified.
  --ttl
    optional    integer    body    **Parameter description**: aging time of the caches of delivered messages on the platform, in minutes. The default value is **1440**. The value of **ttl** must be a multiple of 5, that is, the granularity is 5 minutes. If this parameter is set to **0**, messages are not cached. The maximum cache duration is 1440 minutes, that is, messages are cached for one day.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA CreateMessage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA CreateMessage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "encoding": "none",
    "message": "HelloWorld",
    "message_id": "99b32da9-cd17-4cdf-a286-f6e849cbc364",
    "name": "messageName",
    "payload_format": "standard",
    "properties": {
      "correlation_data": "d4922d8a-6c8e-4396-852c-164aefa6638q",
      "response_topic": "/device/message/response",
      "user_properties": [
        {
          "prop_key": "propKey1",
          "prop_value": "propValue1"
        }
      ]
    },
    "topic": "messageDown",
    "topic_full_name": "/device/message/down",
    "ttl": 1440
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
hcloud IoTDA CreateMessage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  message_id
    string    Message ID, which is specified by you (UUID is recommended). The message ID must be unique under a device. If the ID is not specified, the platform automatically generates one.
  result.status
    string    Message status, including **PENDING**, **DELIVERED**, **FAILED**, and **TIMEOUT**. If the device is offline, the platform caches the message and returns **PENDING**. The platform delivers the message after the device reports data. If the device is online, the platform directly delivers the message. If the message is successfully delivered, the platform returns **DELIVERED**. If the message fails to be delivered, the platform returns **FAILED**. If the message is not delivered to the device within the default time (one day), the platform sets the message status to **TIMEOUT**. In addition, an application can subscribe to the message execution result. The platform pushes the result to the application.
  result.created_time
    string    UTC time when the message was created. The value is in the format of yyyyMMdd'T'HHmmss'Z'.
  result.finished_time
    string    UTC time when the message was delivered to the device, failed to be delivered, or timed out. The value is in the format of yyyyMMdd'T'HHmmss'Z'.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "message_id": "b1224afb-e9f0-4916-8220-b6bab568e888",
  "result": {
    "created_time": "20151212T121212Z",
    "finished_time": "20151212T121213Z",
    "status": "PENDING"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
