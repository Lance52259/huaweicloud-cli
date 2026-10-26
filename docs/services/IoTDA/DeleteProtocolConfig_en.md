# DeleteProtocolConfig

Provides the function to delete a Generic-Protocol configuration, which is only supported by the enterprise edition whitelist.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `DELETE /v5/iot/{{project_id}}/protocol-configs/{{protocol_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA DeleteProtocolConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA DeleteProtocolConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "protocol_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA DeleteProtocolConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
