# BroadcastMessage

This API is used by an application to broadcast a message to all online devices that subscribe to a specified topic. After an application delivers a broadcast message to the platform, the platform returns a response to the application and then broadcasts the message to devices.
Note:
- This API applies only to devices that use the MQTT protocol for access.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/broadcast-messages`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. You can log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID.
  --message
    required    string    body    **Parameter description**: content of the broadcast message. You need to encode the original message using Base64. The length of the encoded message cannot exceed 128 KB.
  --topic_full_name
    required    string    body    **Parameter description**: (mandatory) complete name of the topic for receiving broadcast messages. To broadcast messages to devices, you can use this parameter to specify a complete topic name. Then, the IoT platform sends messages to all online devices that subscribe to the topic in the specified resource space. Broadcast topics do not need to be created on the console, but the topic prefix must be $oc/broadcast/.
  --app_id
    optional    string    body    **Parameter description**: resource space ID. This parameter is optional. If you have multiple resource spaces, you can use this parameter to specify the resource space to which the broadcast message belongs. If this parameter is not specified, the broadcast message will be sent to devices that subscribe the specified topic in the [[default resource space](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0006.html#section0)](tag:hws)[[default resource space](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0006.html#section0)](tag:hws_hk).
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --message_id
    optional    string    body    **Parameter description**: message ID, which is user-defined (UUID is recommended). If the value of **ttl** is greater than 0, the platform caches messages. Ensure that the value of **message_id** is unique. Otherwise, the API returns an error.
    **Value**: The value can contain a maximum of 100 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --ttl
    optional    integer    body    **Parameter description**: aging time of the caches of broadcast messages on the IoT platform, in minutes. The default value is **0**. The value of **ttl** must be a multiple of 5, that is, the granularity is 5 minutes. If **ttl** is set to **0**, broadcast messages are not cached. The maximum cache duration is 1440 minutes, that is, broadcast messages are cached for one day. When the value of **ttl** is greater than 0, the maximum number of devices that can be subscribed to in a topic is **10**. If the number exceeds 10, the API returns an error.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA BroadcastMessage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA BroadcastMessage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
    "message": "SGVsbG9Xb3JsZA==",
    "message_id": "99b32da9-cd17-4cdf-a286-f6e849cbc364",
    "topic_full_name": "$oc/broadcast/test",
    "ttl": 1440
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA BroadcastMessage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  app_id
    string    **Parameter description**: resource space ID.
  topic_full_name
    string    **Parameter description**: complete name of the topic for receiving broadcast messages.
  message_id
    string    Message ID, which is generated by the IoT platform to identify the message.
  created_time
    string    UTC time when the message was created. The value is in the format of yyyyMMdd'T'HHmmss'Z'.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "app_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
  "created_time": "20151212T121212Z",
  "message_id": "b1224afb-e9f0-4916-8220-b6bab568e888",
  "topic_full_name": "$oc/broadcast/test"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
