# ListFunctions

Provides the function of querying codec functions.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/product-functions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
    required    string    query    **Parameter description**: unique ID of the product associated with the device. The value is allocated by the platform after the product is created. For details, see [[Create a Product](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0050.html)](tag:hws_hk).
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --app_id
    optional    string    query    **Parameter description**: resource space ID. This parameter is optional. If you have multiple resource spaces, you can specify this parameter to query products in the specified resource space. If this parameter is not carried, products in all resource spaces are queried.
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA ListFunctions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA ListFunctions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "product_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA ListFunctions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  product_functions.[N].app_id
    string    **Parameter description**: resource space ID. This parameter is optional. If you have multiple resource spaces, you can specify this parameter to query products in the specified resource space. If this parameter is not carried, products in all resource spaces are queried.
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  product_functions.[N].product_id
    string    **Parameter description**: unique ID of the product associated with the device. The value is allocated by the platform after the product is created. For details, see [[Create a Product](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0050.html)](tag:hws_hk).
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  product_functions.[N].function_id
    string    **Parameter description**: function ID, which is a unique ID generated after a function is configured for a product.
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  product_functions.[N].urn
    string    **Parameter description**: uniform resource name (URN) of the function associated with the product.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), hyphens (-), and colons (:) are allowed.
  product_functions.[N].description
    string    **Parameter description**: description of a codec function.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  product_functions.[N].create_time
    string    **Parameter description**: time when a product function was created. **Format**: yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  count
    integer    **Parameter description**: total number of records that meet the query conditions.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "product_functions": [
    {
      "app_id": "0ab87ceecbfc49acbcc8d5acdef3c68c",
      "create_time": "20190303T081011Z",
      "description": "xxx",
      "function_id": "9739d740-4da1-46e1-8075-77145265cd92",
      "product_id": "5ba24f5ebbe8f56f5a14f605",
      "urn": "urn:fss:cn-north-4:46b6f338fc3445b8846c71dfb1fbd9e8:function:java:codecFunc"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
