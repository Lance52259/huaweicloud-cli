# ListProperties

A product model defines properties that the platform can deliver to devices. This API is used by an application to query real-time properties of a device. The device returns the query result to the application.
This API can only be used for MQTT devices. NB-IoT devices are not supported.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/devices/{{device_id}}/properties`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. You can log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID.
  --device_id
    required    string    path    **Parameter description**: ID of the device to which the property is delivered. The ID is unique and is allocated by the platform during device registration.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --service_id
    required    string    query    **Parameter description**: device service ID, which is defined in the product model associated with the device.
```

## Examples

```bash
hcloud IoTDA ListProperties --cli-profile=profileName --project_id=value --device_id=value --service_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    An ID that uniquely identifies a device property query request. It is unique and is allocated by the platform when delivering a command for device property query.
  response
    object    Property execution result reported by the device. The value is in JSON format. The specific format depends on the application and device.
  error_code
    string    Error code of property query execution exceptions.
  error_msg
    string    Error message of property query execution exceptions.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "b1224afb-e9f0-4916-8220-b6bab568e888",
  "response": {
    "services": {
      "eventTime": "20190606T121212Z",
      "properties": {
        "PhV_phsA": "1",
        "PhV_phsB": "2"
      },
      "serviceId": "Temperature"
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
