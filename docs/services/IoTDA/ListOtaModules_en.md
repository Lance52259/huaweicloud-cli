# ListOtaModules

This API is used to query the OTA module list of a specified product.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/ota-upgrades/modules`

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
  --app_id
    required    string    query    **Parameter description**: resource space ID. If you have multiple resource spaces, you can use this parameter to specify the resource space that the upgrade packages to query belong to.
    **Value**: The value can contain up to 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --limit
    optional    integer    query    **Parameter description**: number of records to display on each page.
    **Value**: The value is an integer ranging from 1 to 50. The default value is **10**.
  --marker
    optional    string    query    **Parameter description**: ID of the last record in the previous query. The value is returned by the platform during the previous query. Records are queried in descending order of record IDs (the **marker** value). A newer record will have a larger ID. If **marker** is specified, only the records whose IDs are smaller than **marker** are queried. If **marker** is not specified, the query starts from the record with the largest ID, that is, the latest record. If all data needs to be queried in sequence, this parameter must be filled with the value of **marker** returned in the last query response each time.**Value**: The value must contain 24 hexadecimal characters. The default value is **ffffffffffffffffffffffff**.
  --offset
    optional    integer    query    **Parameter description**: If **offset** is set to *N*, the query starts from the *N+1* record after the last record in the previous query. The value is an integer ranging from 0 to 500. The default value is **0**. If **offset** is set to **0**, the output starts from the first record after the last record in the previous query. To ensure API performance, you can use this parameter together with **marker** to turn pages. For example, if there are 50 records on each page, you can directly specify **offset** to jump to the specified page within page 1 to 11. If you want to view records displayed on pages 12 to 22, you need to use the **marker** value returned on page 11 as the **marker** value for the next query.**Value**: The value is an integer ranging from 0 to 500. The default value is **0**.
  --product_id
    optional    string    query    **Parameter description**: unique ID of the product associated with the device. The value is allocated by the platform after the product is created. For details, see [[Create a Product](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0050.html)](tag:hws_hk).
    **Value**: The value can contain up to 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA ListOtaModules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA ListOtaModules --skeleton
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
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "product_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA ListOtaModules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  modules.[N].module_id
    string    OTA module ID.
  modules.[N].app_id
    string    Resource space ID.
  modules.[N].product_id
    string    ID of the product associated with the OTA module.
  modules.[N].product_name
    string    Name of the product associated with the OTA module.
  modules.[N].module_name
    string    OTA module name.
  modules.[N].alias_name
    string    OTA module alias.
  modules.[N].description
    string    Module description.
  modules.[N].create_time
    string    Time when the OTA module is created. The format is yyyyMMdd'T'HHmmss'Z'.
  page.count
    integer    Total number of records that meet the query conditions.
  page.marker
    string    ID of the last record in this query, which can be used in the next query.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "modules": [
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
  ],
  "page": {
    "count": 10,
    "marker": "5c90fa7d3c4e4405e8525079"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
