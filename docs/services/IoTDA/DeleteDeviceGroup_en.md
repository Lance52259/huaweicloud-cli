# DeleteDeviceGroup

This API is used by an application to delete a specific device group. If the device group contains child device groups or devices, the child device groups need to be deleted or the devices need to be removed from the device group first.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `DELETE /v5/iot/{{project_id}}/device-group/{{group_id}}`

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
hcloud IoTDA DeleteDeviceGroup --cli-profile=profileName --project_id=value --group_id=value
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
