# CreateDeviceProxy

This API is used by an application to create a dynamic device proxy rule on the IoT platform for a child device to select a gateway to go online and report messages. That is, a child device under any gateway in the proxy group can go online through other devices in the proxy group. For details, see [[Gateway Updating Child Device Status](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_3022.html)](tag:hws_hk)) and [[Gateway Reporting Device Properties in Batches](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_3006.html)](tag:hws_hk)).
- Max. device proxies for an instance: 10.
- Max. TPS for an account to call this API: 1 (one request per second).

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/device-proxies`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. Unique identifier of each instance in the physical multi-tenant scenario. Mandatory for professional editions and recommended in other cases. Log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID. For details, see [[Viewing Instance Details](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0121.html)](tag:hws_hk).
  --Sp-Auth-Token
    optional    string    header    SP user token. Obtain it by calling the IoBPS service.
  --Stage-Auth-Token
    optional    string    header    Stage user token, which is provided only for the IoT Stage service.
  --app_id
    required    string    body    **Parameter description**: resource space ID, which specifies the resource space to which the created device belongs.
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --proxy_devices.[N]
    required    array<string>    body    **Parameter description**: device proxy list. All devices in the list share the gateway permission. That is, child devices under any gateway in the list can go online through any gateway in the group and report data.
    **Value**: Enter two to ten device IDs in the list. A device ID can contain up to 128 characters, including letters, digits, underscores (_), and hyphens (-). Recommended min. ID length: 4 characters.
  --proxy_name
    required    string    body    **Parameter description**: device proxy name.
  --effective_time_range.end_time
    optional    string    body    Time when the device proxy expires. The value must be later than the value of **start_time**. Format (UTC time): yyyyMMdd'T'HHmmss'Z'.
  --effective_time_range.start_time
    optional    string    body    Time when the device proxy starts to take effect. Format (UTC time): yyyyMMdd'T'HHmmss'Z'.
```

## Examples

1. Run `hcloud IoTDA CreateDeviceProxy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA CreateDeviceProxy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "app_id": "value",
    "effective_time_range": {
      "end_time": "value",
      "start_time": "value"
    },
    "proxy_devices": [
      {}
    ],
    "proxy_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud IoTDA CreateDeviceProxy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  proxy_id
    string    **Parameter description**: proxy ID, which uniquely identifies a proxy rule.
  proxy_name
    string    **Parameter description**: device proxy name.
  proxy_devices.[N]
    array<string>    **Parameter description**: device proxy group. All devices in the group share the gateway permission. That is, child devices under any gateway in the group can go online through any gateway in the group and report data.
  effective_time_range.start_time
    string    Time when the device proxy starts to take effect. Format (UTC time): yyyyMMdd'T'HHmmss'Z'.
  effective_time_range.end_time
    string    Time when the device proxy expires. The value must be later than the value of **start_time**. Format (UTC time): yyyyMMdd'T'HHmmss'Z'.
  app_id
    string    **Parameter description**: resource space ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "app_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
  "effective_time_range": {
    "end_time": "20210812T121212Z",
    "start_time": "20200812T121212Z"
  },
  "proxy_devices": [
    "d4922d8a-6c8e-4396-852c-164aefa6638f",
    "d4922d8a-6c8e-4396-852c-164aefa6638g"
  ],
  "proxy_id": "04ed32dc1b0025b52fe3c01a27c2babc",
  "proxy_name": "testAPP01"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
