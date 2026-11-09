# ChangeGateway

This API is used by an application to modify a child device gateway in the IoT platform.
- You can only modify the gateway of a child device.
- The target gateway must be in the same resource space as the current device.
- The target gateway ID cannot be the same as the current one.
- You cannot modify the gateway of a device with child devices.
- Supported child device level: 2.
- This API can be used to switch gateway for only one device at a time. For details about how to switch gateway for multiple devices in batches, see [[Create a Batch Task](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0045.html)](tag:hws_hk).

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/devices/{{device_id}}/change-gateway`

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
    optional    string    header    SP user token. Call the IoBPS service to obtain the SP user token.
  --Stage-Auth-Token
    optional    string    header    Stage user token, which is provided only for the IoT Stage service.
  --device_id
    required    string    path    **Parameter description**: device ID, which uniquely identifies a device. The value of this parameter is specified during device registration or allocated by the platform.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --gateway_id
    required    string    body    网关ID，用于标识设备所属的父设备，即父设备的设备ID。
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA ChangeGateway --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA ChangeGateway --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "gateway_id": "d4922d8a-6c8e-4396-852c-164aefa6638f"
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
hcloud IoTDA ChangeGateway --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
