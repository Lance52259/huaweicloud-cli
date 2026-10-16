# DeleteDeviceMessage

This API is used by an application to delete a message with a specified ID delivered by the platform to a device.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `DELETE /v5/iot/{{project_id}}/devices/{{device_id}}/messages/{{message_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud IoTDA DeleteDeviceMessage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA DeleteDeviceMessage --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "device_id": "value",
    "message_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTDA DeleteDeviceMessage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
