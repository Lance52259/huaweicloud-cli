# DeleteDeviceMessage

This API is used by an application to delete a message with a specified ID delivered by the platform to a device.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `DELETE /v5/iot/{{project_id}}/devices/{{device_id}}/messages/{{message_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. You can log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID.
  --Sp-Auth-Token
    optional    string    header    SP user token. Obtain it by calling the IoBPS service.
  --Stage-Auth-Token
    optional    string    header    Stage user token, which is provided only for the IoT Stage service.
  --device_id
    required    string    path    **Parameter description**: ID of the device to which the message is delivered. The ID is unique and is allocated by the platform during device registration.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --message_id
    required    string    path    **Parameter description**: ID of the delivered message. The ID is unique and is allocated by the platform during message delivery.
    **Value**: The value can contain a maximum of 100 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA DeleteDeviceMessage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA DeleteDeviceMessage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "device_id": "value",
    "message_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA DeleteDeviceMessage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 204) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 204)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
