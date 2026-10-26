# ListProducts

This API is used by an application to query the list of product models that have been imported to the platform.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/products`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. You can log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID.
  --app_id
    optional    string    query    **Parameter description**: resource space ID. This parameter is optional. It is used by users who have multiple resource spaces to query the product list of a specified resource space. If this parameter is not carried, the list of all products of the user will be returned.
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --limit
    optional    integer    query    **Parameter description**: number of records to display on each page.
    **Value**: The value is an integer ranging from 1 to 50. The default value is **10**.
  --marker
    optional    string    query    **Parameter description**: ID of the last record in the previous query. The value is returned by the platform during the previous query. Records are queried in descending order of record IDs (the **marker** value). A newer record will have a larger ID. If **marker** is specified, only the records whose IDs are smaller than **marker** are queried. If **marker** is not specified, the query starts from the record with the largest ID, that is, the latest record. If all data needs to be queried in sequence, this parameter must be filled with the value of **marker** returned in the last query response each time.
    **Value**: The value is a string of 24 hexadecimal characters. The default value is **ffffffffffffffffffffffff**.
  --offset
    optional    integer    query    **Parameter description**: If **offset** is set to *N*, the query starts from the *N+1* record after the last record in the previous query. If **offset** is set to **0**, the output starts from the first record after the last record in the previous query. To ensure API performance, you can use this parameter together with **marker** to turn pages. For example, if there are 50 records on each page, you can directly specify **offset** to jump to the specified page within page 1 and 11. If you want to view records displayed on pages 12 to 22, you need to use the **marker** value returned on page 11 as the **marker** value for the next query.
    **Value**: The value is an integer ranging from 0 to 500. The default value is **0**.
  --product_name
    optional    string    query    **Parameter description**: product name. **Value**: The value can contain a maximum of 64 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA ListProducts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA ListProducts --skeleton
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
    "product_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA ListProducts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  products.[N].app_id
    string    Resource space ID.
  products.[N].app_name
    string    Resource space name.
  products.[N].product_id
    string    Product ID, which uniquely identifies a product. It is allocated by the platform after the product is created on the platform.
  products.[N].name
    string    Product name.
  products.[N].device_type
    string    Device type.
  products.[N].protocol_type
    string    Protocol used by a device. Options: **MQTT**, **CoAP**, **HTTP**, **HTTPS**, **Modbus**, **ONVIF**, **OPC-UA**, **OPC-DA**, **TCP**, **UDP**, and **Other**.
  products.[N].data_format
    string    Format of the data reported by the device. Options: **json** and **binary**.
  products.[N].manufacturer_name
    string    Manufacturer name.
  products.[N].industry
    string    Industry to which the device belongs.
  products.[N].description
    string    Product description.
  products.[N].create_time
    string    Time when a product was created on the platform. The format is yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  page.count
    integer    Total number of records that meet the query conditions.
  page.marker
    string    ID of the last record in this query, which can be used in the next query.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page": {
    "count": 10,
    "marker": "5c90fa7d3c4e4405e8525079"
  },
  "products": [
    {
      "app_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
      "app_name": "testAPP01",
      "create_time": "20190303T081011Z",
      "data_format": "json",
      "description": "this is a thermometer produced by Huawei",
      "device_type": "Thermometer",
      "industry": "smartCity",
      "manufacturer_name": "ABC",
      "name": "Thermometer",
      "product_id": "5ba24f5ebbe8f56f5a14f605",
      "protocol_type": "MQTT"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
