# ListDeviceGroupsByDevice

This API is used by an application to query the list of device groups to which a device in the IoT platform is added. This API is supported only by standard and enterprise editions.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/devices/{{device_id}}/list-device-group`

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
    optional    string    header    SP user token. Call the IoBPS service to obtain the SP user token.
  --device_id
    required    string    path    **Parameter description**: device ID, which uniquely identifies a device. The value of this parameter is specified during device registration or allocated by the platform. If the value is allocated by the platform, the value is in the format of *[product_id]*_*[node_id]*.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
```

## Examples

```bash
hcloud IoTDA ListDeviceGroupsByDevice --cli-profile=profileName --project_id=value --device_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  device_groups.[N].group_id
    string    Device group ID. The ID is unique and is allocated by the platform during device group creation.
  device_groups.[N].name
    string    Device group name, which must be unique in a single resource space.
  device_groups.[N].description
    string    Device group description.
  device_groups.[N].super_group_id
    string    ID of the parent device group.
  device_groups.[N].group_type
    string    **Parameter description**: device group type. A static device group is used by default. When a dynamic device group is used, enter the dynamic device group rule.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "device_groups": [
    {
      "description": "Group A",
      "group_id": "04ed32dc1b0025b52fe3c01a27c2babc",
      "group_type": "STATIC",
      "name": "GroupA",
      "super_group_id": "04ed32dc1b0025b52fe3c01a27c2b0a8"
    }
  ],
  "page": {
    "count": 10,
    "marker": "5c90fa7d3c4e4405e8525079"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
