# ResetBridgeSecret

This API is used by an application to reset the bridge secret on the IoT platform.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/bridges/{{bridge_id}}/reset-secret`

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
  --bridge_id
    required    string    path    Bridge ID.
  --force_disconnect
    optional    boolean    body    Whether to forcibly disconnect a bridge. Only persistent connections are supported.
```

## Examples

1. Run `hcloud IoTDA ResetBridgeSecret --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA ResetBridgeSecret --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "force_disconnect": true
  },
  "path": {
    "bridge_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTDA ResetBridgeSecret --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  bridge_id
    string    Bridge ID.
  secret
    string    Bridge secret.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bridge_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
  "secret": "3b935a250c50dc2c6d481d048cefdc3c"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
