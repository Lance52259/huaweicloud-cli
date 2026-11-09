# UpdateDeviceProxy

This API is used by an application to modify the basic information of a specific device proxy on the IoT platform.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `PUT /v5/iot/{{project_id}}/device-proxies/{{proxy_id}}`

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
  --Stage-Auth-Token
    optional    string    header    Stage user token, which is provided only for the IoT Stage service.
  --proxy_id
    required    string    path    **Parameter description**: device proxy ID, which uniquely identifies a device proxy. The value of this parameter is allocated by the IoT platform during device proxy registration.
  --effective_time_range.end_time
    optional    string    body    Time when the device proxy expires. The value must be later than the value of **start_time**. Format (UTC time): yyyyMMdd'T'HHmmss'Z'.
  --effective_time_range.start_time
    optional    string    body    Time when the device proxy starts to take effect. Format (UTC time): yyyyMMdd'T'HHmmss'Z'.
  --proxy_devices.[N]
    optional    array<string>    body    **Parameter description**: device proxy list. All devices in the list share the gateway permission. That is, child devices under any gateway in the list can go online through any gateway in the group and report data.
    **Value**: Enter two to ten device IDs in the list. A device ID can contain up to 128 characters, including letters, digits, underscores (_), and hyphens (-). Recommended min. ID length: 4 characters.
  --proxy_name
    optional    string    body    **Parameter description**: device proxy name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA UpdateDeviceProxy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA UpdateDeviceProxy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "effective_time_range": {
      "end_time": "20200812T121212Z",
      "start_time": "20200812T121212Z"
    },
    "proxy_devices": [
      {}
    ],
    "proxy_name": "jeQDJQZltU8iKgFFoW060F5SGZka"
  },
  "path": {
    "project_id": "value",
    "proxy_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA UpdateDeviceProxy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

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

### Successful response example (HTTP 200)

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
