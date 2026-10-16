# ShowDeviceGroup

This API is used by an application to query details about a specific device group.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/device-group/{{group_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. You can log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID.
  --group_id
    required    string    path    **Parameter description**: device group ID. The ID is unique and is allocated by the platform during device group creation.
    **Value**: The value can contain a maximum of 36 characters, including hexadecimal strings and hyphens (-).
```

## Examples

```bash
hcloud IoTDA ShowDeviceGroup --cli-profile=profileName --project_id=value --group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  group_id
    string    Device group ID. The ID is unique and is allocated by the platform during device group creation.
  name
    string    Device group name, which must be unique in a single resource space.
  description
    string    Device group description.
  super_group_id
    string    ID of the parent device group.
  group_type
    string    Device group type, which can be dynamic or static.
  dynamic_group_rule
    string    Dynamic device group rule.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "description": "GroupA",
  "group_id": "04ed32dc1b0025b52fe3c01a27c2babc",
  "group_type": "STATIC",
  "name": "GroupA",
  "super_group_id": "04ed32dc1b0025b52fe3c01a27c2b0a8"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
