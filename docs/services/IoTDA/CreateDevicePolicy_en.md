# CreateDevicePolicy

This API is used by an application to create a policy on the IoT platform. The policy takes effect only after being bound to a device or product.
- A maximum of 50 device policies can be created for an instance.
- This API is supported only by **standard and enterprise editions**.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/device-policies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. Unique identifier of each instance in the physical multi-tenant scenario. Mandatory for professional editions and recommended in other cases. Log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID. For details, see [[Viewing Instance Details](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0121.html)](tag:hws_hk).
  --Sp-Auth-Token
    optional    string    header    SP user token. Obtain it by calling the IoBPS service.
  --policy_name
    required    string    body    **Parameter description**: policy name.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --statement.[N].actions.[N]
    required    array<string>    body    Specifies the operation allowed or denied by the policy. Format: *Service name:Resource:Operation*. Options:
    - **iotda:devices:publish**: The device uses MQTT to publish messages.
    - **iotda:devices:subscribe**: The device uses MQTT to subscribe to messages.
  --statement.[N].effect
    required    string    body    Specifies whether to allow or reject the operation. If there are both **ALLOW** and **DENY** statements, the **DENY** statement takes precedence.
    - **ALLOW**
    - **DENY**
  --statement.[N].resources.[N]
    required    array<string>    body    Specifies the resource on which the operation is allowed or rejected. Format: *Resource type:Resource name*. For example, the resource subscribed by the device is **topic:/v1/${devices.deviceId}/test/hello**.
  --app_id
    optional    string    body    **Parameter description**: resource space ID. This parameter is optional. If you have multiple resource spaces, you can use this parameter to specify the resource space to which the device to create will belong. If this parameter is not specified, the device to create will belong to the [[default resource space](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0006.html#section0)](tag:hws_hk).
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA CreateDevicePolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA CreateDevicePolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
    "policy_name": "myPolicy",
    "statement": [
      {
        "actions": [
          {}
        ],
        "effect": "ALLOW",
        "resources": [
          {}
        ]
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
hcloud IoTDA CreateDevicePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  app_id
    string    **Parameter description**: resource space ID.
  policy_id
    string    Policy ID.
  policy_name
    string    Policy name.
  statement.[N].effect
    string    Specifies whether to allow or reject the operation. If there are both **ALLOW** and **DENY** statements, the **DENY** statement takes precedence.
    - **ALLOW**
    - **DENY**
  statement.[N].actions.[N]
    array<string>    Specifies the operation allowed or denied by the policy. Format: *Service name:Resource:Operation*. Options:
    - **iotda:devices:publish**: The device uses MQTT to publish messages.
    - **iotda:devices:subscribe**: The device uses MQTT to subscribe to messages.
  statement.[N].resources.[N]
    array<string>    Specifies the resource on which the operation is allowed or rejected. Format: *Resource type:Resource name*. For example, the resource subscribed by the device is **topic:/v1/${devices.deviceId}/test/hello**.
  create_time
    string    Time when the policy was created on the IoT platform. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  update_time
    string    Time when the policy was updated on the IoT platform. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "app_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
  "create_time": "20230810T070547Z",
  "policy_id": "5c90fa7d3c4e4405e8525079",
  "policy_name": "testPolicy",
  "statement": [
    {
      "actions": [
        "iotda:devices:publish",
        "iotda:devices:subscribe"
      ],
      "effect": "ALLOW",
      "resources": [
        "topic:/v1/${devices.deviceId}/test/hello",
        "topic:/v1/${devices.productId}/test/hello"
      ]
    }
  ],
  "update_time": "20230810T070547Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
