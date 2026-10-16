# ShowHarmonySoftBus

This API is used by an application to query a HarmonyOS soft bus by ID.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/harmony-soft-bus/{{bus_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. Log in to the IoTDA console and choose **Overview** in the navigation pane to check the instance ID.
  --Sp-Auth-Token
    optional    string    header    SP user token. Call the IoBPS service to obtain.
  --bus_id
    required    string    path    **Parameter description**: Unique ID of a HarmonyOS soft bus, which is allocated by the IoT platform when the soft bus is created.
    **Value**: The value can contain a maximum of 36 characters, including hexadecimal strings and hyphens (-).
```

## Examples

```bash
hcloud IoTDA ShowHarmonySoftBus --cli-profile=profileName --project_id=value --bus_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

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

### Successful response example (HTTP 200)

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
