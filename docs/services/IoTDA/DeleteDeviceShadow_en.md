# DeleteDeviceShadow

This API is used by an application to delete the device shadow of a specific device, including the desired device properties (in the **desired** section) and the latest properties reported by the device (in the **reported** section).

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `DELETE /v5/iot/{{project_id}}/devices/{{device_id}}/shadow`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. Unique identifier of each instance in the physical multi-tenant scenario. Mandatory for professional editions and recommended in other cases. Log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID. For details, see [[Viewing Instance Details](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0079.html#section1)](tag:hws_hk).
  --Sp-Auth-Token
    optional    string    header    SP user token. Obtain it by calling the IoBPS service.
  --Stage-Auth-Token
    optional    string    header    Stage user token, which is provided only for the IoT Stage service.
  --device_id
    required    string    path    **Parameter description**: a unique ID that identifies a device. The value of this parameter is specified during device registration or allocated by the platform.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
```

## Examples

1. Run `hcloud IoTDA DeleteDeviceShadow --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA DeleteDeviceShadow --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "device_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTDA DeleteDeviceShadow --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
