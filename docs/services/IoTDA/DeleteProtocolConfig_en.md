# DeleteProtocolConfig

Provides the function to delete a Generic-Protocol configuration, which is only supported by the enterprise edition whitelist.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `DELETE /v5/iot/{{project_id}}/protocol-configs/{{protocol_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This is the unique identifier of each instance under physical multi-tenancy. It is recommended to carry this parameter. You must carry this parameter when using the professional edition. You can view the current instance ID on the Overview page of the IoTDA console. For details, see [[Viewing Instance Details](https://support.huaweicloud.com/usermanual-iothub/iot_01_0079.html#section1)](tag:hws) [[Viewing Instance Details](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0079.html#section1)](tag:hws_hk).
  --Sp-Auth-Token
    optional    string    header    **Parameter description**: SP user token. Obtain the SP user token by calling the IoBPS service.
  --Stage-Auth-Token
    optional    string    header    **Parameter description**: Stage user token, only provided to IoStage service.
  --protocol_id
    required    string    path    **Parameter description**: Generic-Protocol configuration ID.
```

## Examples

1. Run `hcloud IoTDA DeleteProtocolConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA DeleteProtocolConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value",
    "protocol_id": "value"
  }
}
```

```bash
hcloud IoTDA DeleteProtocolConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
