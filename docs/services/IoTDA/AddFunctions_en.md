# AddFunctions

Provides the function of creating codec functions.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/product-functions`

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
  --product_id
    required    string    body    **Parameter description**: unique ID of the product associated with the device. The value is allocated by the platform after the product is created. For details, see [[Create a Product](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0050.html)](tag:hws_hk).
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --urn
    required    string    body    **Parameter description**: uniform resource name (URN) of the function associated with the product.
    **Value**: The value can contain a maximum of 256 characters. Only letters, digits, underscores (_), hyphens (-), and colons (:) are allowed.
  --app_id
    optional    string    body    **Parameter description**: resource space ID. This parameter is optional. If you have multiple resource spaces, you can specify this parameter to query products in the specified resource space. If this parameter is not carried, products in all resource spaces are queried.
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --description
    optional    string    body    **Parameter description**: description of a codec function.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
```

## Examples

1. Run `hcloud IoTDA AddFunctions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA AddFunctions --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "app_id": "value",
    "description": "value",
    "product_id": "value",
    "urn": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud IoTDA AddFunctions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  app_id
    string    **Parameter description**: resource space ID. This parameter is optional. If you have multiple resource spaces, you can specify this parameter to query products in the specified resource space. If this parameter is not carried, products in all resource spaces are queried.
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  product_id
    string    **Parameter description**: unique ID of the product associated with the device. The value is allocated by the platform after the product is created. For details, see [[Create a Product](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0050.html)](tag:hws_hk).
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  function_id
    string    **Parameter description**: function ID, which is a unique ID generated after a function is configured for a product.
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  urn
    string    **Parameter description**: uniform resource name (URN) of the function associated with the product.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), hyphens (-), and colons (:) are allowed.
  description
    string    **Parameter description**: description of a codec function.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  create_time
    string    **Parameter description**: time when a product function was created. **Format**: yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "app_id": "0ab87ceecbfc49acbcc8d5acdef3c68c",
  "create_time": "20190303T081011Z",
  "description": "xxx",
  "function_id": "9739d740-4da1-46e1-8075-77145265cd92",
  "product_id": "5ba24f5ebbe8f56f5a14f605",
  "urn": "urn:fss:cn-north-4:46b6f338fc3445b8846c71dfb1fbd9e8:function:java:codecFunc"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
