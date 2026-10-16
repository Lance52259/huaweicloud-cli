# CreateOtaModule

This API is used to create an OTA module for a product. Max. 10 custom OTA modules for a product.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/ota-upgrades/modules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. Unique identifier of each instance in the physical multi-tenant scenario. Mandatory for professional editions and recommended in other cases. Log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID. For details, see [[Viewing Instance Details](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0079.html#section1)](tag:hws_hk).
  --Sp-Auth-Token
    optional    string    header    **Parameter description**: SP user token. Obtain it by calling the IoBPS service.
  --Stage-Auth-Token
    optional    string    header    **Parameter description**: Stage user token, which is provided only for the IoT Stage service.
  --app_id
    required    string    body    **Parameter description**: resource space ID. If you have multiple resource spaces, you can use this parameter to specify the resource space that the upgrade package to create will belong to.
    **Value**: The value can contain up to 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --module_name
    required    string    body    **Parameter description**: OTA module name, which is unique under the product and cannot be changed.
    **Value**: The value can contain up to 64 characters. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
  --product_id
    required    string    body    **Parameter description**: unique ID of the product associated with the device. The value is allocated by the platform after the product is created. For details, see [[Create a Product](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0050.html)](tag:hws_hk).
    **Value**: The value can contain up to 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --alias_name
    optional    string    body    **Parameter description**: OTA module alias.
    **Value**: The value can contain up to 64 characters. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
  --description
    optional    string    body    **Parameter description**: module function description.
    **Value**: a maximum of 1,024 characters.
```

## Examples

1. Run `hcloud IoTDA CreateOtaModule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA CreateOtaModule --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "alias_name": "value",
    "app_id": "value",
    "description": "value",
    "module_name": "value",
    "product_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud IoTDA CreateOtaModule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  module_id
    string    OTA module ID.
  app_id
    string    Resource space ID.
  product_id
    string    ID of the product associated with the OTA module.
  product_name
    string    Name of the product associated with the OTA module.
  module_name
    string    OTA module name.
  alias_name
    string    OTA module alias.
  description
    string    Module description.
  create_time
    string    Time when the OTA module is created. The format is yyyyMMdd'T'HHmmss'Z'.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "alias_name": "Micro Controller Unit",
  "app_id": "61f7e74d036aca5be29e1ed4",
  "create_time": "20230211T121212Z",
  "description": "Microcontroller unit firmware module.",
  "module_id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
  "module_name": "MCU",
  "product_id": "5ba24f5ebbe8f56f5a14f605",
  "product_name": "Thermometer"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
