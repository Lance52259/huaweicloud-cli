# AddBridge

This API is used by an application to create a bridge on the IoT platform. Only the created bridge can connect to the platform.
- An instance supports a maximum of 20 bridges.
- This API is supported only by **standard and enterprise editions**.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/bridges`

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
  --bridge_name
    required    string    body    Bridge name.
  --bridge_id
    optional    string    body    Bridge ID.
```

## Examples

1. Run `hcloud IoTDA AddBridge --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA AddBridge --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bridge_id": "value",
    "bridge_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud IoTDA AddBridge --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  bridge_id
    string    Bridge ID, which uniquely identifies a bridge. The value of this parameter is specified during bridge registration or allocated by the platform.
  bridge_name
    string    Bridge name.
  auth_info.auth_type
    string    Authentication mode. Currently, secret authentication (SECRET) is supported. If you use secret authentication, specify the **secret** parameter. If **auth_type** is not set, the secret authentication is used.
  auth_info.secret
    string    Bridge secret. This parameter is mandatory when **auth_type** is **SECRET**.
  create_time
    string    Time when the bridge was registered on the platform. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "auth_info": {
    "auth_type": "SECRET",
    "secret": "3b935a250c50dc2c6d481d048cefdc3c"
  },
  "bridge_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
  "bridge_name": "dianabridge"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
