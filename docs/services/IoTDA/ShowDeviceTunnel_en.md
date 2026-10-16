# ShowDeviceTunnel

Users can use this API to query the information and connection status of a device tunnel in a project. This API is used by an application to query the status of a device tunnel from the IoT platform.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/tunnels/{{tunnel_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. You can log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID.
  --Sp-Auth-Token
    optional    string    header    SP user token. Call the IoBPS service to obtain the SP user token.
  --tunnel_id
    required    string    path    Tunnel ID.
```

## Examples

```bash
hcloud IoTDA ShowDeviceTunnel --cli-profile=profileName --project_id=value --tunnel_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tunnel_id
    string    Tunnel ID.
  device_id
    string    Device ID.
  create_time
    string    Time when a tunnel was created. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  closed_time
    string    Time when a tunnel was updated. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  status
    string    Tunnel status. Options: **CLOSED** and **OPEN**.
  source_connect_state.last_update_time
    string    Time when the latest tunnel status was updated. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  source_connect_state.status
    string    Client connection status. Options: **CONNECTED** and **DISCONNECTED**.
  device_connect_state.last_update_time
    string    Time when the latest tunnel status was updated. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  device_connect_state.status
    string    Client connection status. Options: **CONNECTED** and **DISCONNECTED**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "closed_time": "20190303T081011Z",
  "create_time": "20190303T081011Z",
  "device_connect_state": {
    "last_update_time": "20190303T081011Z",
    "status": "CONNECTED"
  },
  "device_id": "1a7ffc5c-d89c-44dd-8265-b1653d951ce0",
  "source_connect_state": {
    "last_update_time": "20190303T081011Z",
    "status": "CONNECTED"
  },
  "status": "CLOSED",
  "tunnel_id": "d144a524-1997-4b99-94bf-f27128da8a34"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
