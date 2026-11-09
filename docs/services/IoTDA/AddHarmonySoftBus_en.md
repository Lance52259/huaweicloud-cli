# AddHarmonySoftBus

This API is used by an application to create a HarmonyOS soft bus.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/harmony-soft-bus`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. Log in to the IoTDA console and choose **Overview** in the navigation pane to check the instance ID.
  --Sp-Auth-Token
    optional    string    header    SP user token. Call the IoBPS service to obtain.
  --app_id
    optional    string    body    **Parameter description**: resource space ID. This parameter is optional. If you have multiple resource spaces, you can use this parameter to specify the resource space to which the device group to create will belong. If this parameter is not specified, the device group to create will belong to the [default resource space](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0006.html#section0).
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --bus_name
    optional    string    body    **Parameter description**: Name of the HarmonyOS soft bus group, which must be unique in a resource space.
    **Value**: The value can contain a maximum of 64 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  --group_id
    optional    string    body    **Parameter description**: device group ID. The ID is unique and is allocated by the platform during device group creation.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA AddHarmonySoftBus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA AddHarmonySoftBus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
    "bus_name": "GroupA",
    "group_id": "04ed32dc1b0025b52fe3c01a27c2b0a8"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA AddHarmonySoftBus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  bus_id
    string    Unique ID of a HarmonyOS soft bus, which is allocated by the IoT platform when the soft bus is created.
  bus_name
    string    HarmonyOS soft bus name, which must be unique in a single resource space.
  group_id
    string    ID of a device group.
  app_id
    string    **Parameter description**: resource space ID. This parameter is optional. If you have multiple resource spaces, you can use this parameter to specify the resource space to which the device group to create will belong. If this parameter is not specified, the device group to create will belong to the [default resource space](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0006.html#section0).
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  status
    string    HarmonyOS soft bus group information synchronization status.
    - **Synchronized**
    - **Synchronizing**
    - **ToBeSynchronized**
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "app_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
  "bus_id": "04ed32dc1b0025b52fe3c01a27c2babc",
  "bus_name": "BusA",
  "group_id": "04ed32dc1b0025b52fe3c01a27c2b0a8",
  "status": "Synchronized"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
