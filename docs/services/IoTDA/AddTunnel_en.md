# AddTunnel

API for creating a device tunnel.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/tunnels`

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
  --device_id
    required    string    body    **Parameter description**: device ID.
```

## Examples

```bash
hcloud IoTDA AddTunnel --cli-profile=profileName --project_id=value --device_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  tunnel_id
    string    Tunnel ID.
  tunnel_access_token
    string    Authentication information.
  expires_in
    integer    Validity period of authentication information, in seconds.
  tunnel_uri
    string    WebSocket access address.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "expires_in": 86400,
  "tunnel_access_token": "MIIDkgYJKoZIhvcNAQcCoIIDgzCCXXXXX",
  "tunnel_id": "d144a524-1997-4b99-94bf-f27128da8a34",
  "tunnel_uri": "wss://tunnel.st1.iotda-app.cn-XXX.myhuaweicloud.com/v5/iot/tunnels/XXX/source-connect"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
