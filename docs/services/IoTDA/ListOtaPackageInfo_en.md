# ListOtaPackageInfo

This API is used to query upgrade packages associated with OBS objects.
To use this API, grant IoTDA instances the permission to access OBS and the KMS Administrator permissions. On the [[IAM console](https://console.huaweicloud.com/iam/?locale=en-us#/iam)](tag:hws)[[IAM console](https://console-intl.huaweicloud.com/iam/?locale=en-us#/iam)](tag:hws_hk), choose **Agencies**, locate the **iotda_admin_trust** agency, and grant **KMS Administrator** and **OBS OperateAccess** permissions to the agency.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/ota-upgrades/packages`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. You can log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID.
  --package_type
    required    string    query    **Parameter description**: type of the upgrade package.
    **Options**: For a software package, set this parameter to **softwarePackage**. For a firmware package, set this parameter to **firmwarePackage**. For a module package, set this parameter to **modulePackage**.
  --app_id
    optional    string    query    **Parameter description**: resource space ID. If you have multiple resource spaces, you can use this parameter to specify the resource space that the upgrade packages to query belong to.
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --limit
    optional    integer    query    **Parameter description**: number of records to display on each page.
    **Value**: The value is an integer ranging from 1 to 50. The default value is **10**.
  --marker
    optional    string    query    **Parameter description**: ID of the last record in the previous query. The value is returned by the platform during the previous query. Records are queried in descending order of record IDs (the **marker** value). A newer record will have a larger ID. If **marker** is specified, only the records whose IDs are smaller than **marker** are queried. If **marker** is not specified, the query starts from the record with the largest ID, that is, the latest record. If all data needs to be queried in sequence, this parameter must be filled with the value of **marker** returned in the last query response each time. **Value**: The value is a string of 24 hexadecimal characters. The default value is **ffffffffffffffffffffffff**.
  --offset
    optional    integer    query    **Parameter description**: If **offset** is set to *N*, the query starts from the *N+1* record after the last record in the previous query. The value is an integer ranging from 0 to 500. The default value is **0**. If **offset** is set to **0**, the output starts from the first record after the last record in the previous query. To ensure API performance, you can use this parameter together with **marker** to turn pages. For example, if there are 50 records on each page, you can directly specify **offset** to jump to the specified page within page 1 and 11. If you want to view records displayed on pages 12 to 22, you need to use the **marker** value returned on page 11 as the **marker** value for the next query. **Value**: The value is an integer ranging from 0 to 500. The default value is **0**.
  --product_id
    optional    string    query    **Parameter description**: unique ID of the product associated with the device. The value is allocated by the platform after the product is created. For details, see [[Creating a Product](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0050.html)](tag:hws)[[Creating a Product](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0050.html)](tag:hws_hk).
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --version
    optional    string    query    **Parameter description**: version number of the upgrade package.
    **Value**: The value can contain a maximum of 256 characters. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA ListOtaPackageInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA ListOtaPackageInfo --skeleton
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
    "package_type": "value",
    "product_id": "value",
    "version": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA ListOtaPackageInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  packages.[N].package_id
    string    **Parameter description**: upgrade package ID, which uniquely identifies an upgrade package. The value is allocated by the IoT platform.
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, and hyphens (-) are allowed.
  packages.[N].app_id
    string    **Parameter description**: resource space ID.
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  packages.[N].package_type
    string    **Parameter description**: type of the upgrade package.
    **Options**: For a software package, set this parameter to **softwarePackage**. For a firmware package, set this parameter to **firmwarePackage**.
  packages.[N].product_id
    string    **Parameter description**: unique ID of the product associated with the device. The value is allocated by the platform after the product is created. For details, see [[Creating a Product](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0050.html)](tag:hws)[[Creating a Product](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0050.html)](tag:hws_hk).
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  packages.[N].product_name
    string    Product name associated with the device.
  packages.[N].module_name
    string    **Parameter description**: OTA module name, which is unique under the product and cannot be changed.
    **Value**: The value can contain up to 64 characters. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
  packages.[N].version
    string    **Parameter description**: version number of the upgrade package.
    **Value**: The value can contain a maximum of 256 characters. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
  packages.[N].support_source_versions.[N]
    array<string>    **Parameter description**: list of source versions that support the upgrade of this version package. Up to 20 source versions are supported.
    **Value**: A source version number can contain only letters, digits, underscores (_), hyphens (-), and periods (.).
  packages.[N].description
    string    **Parameter description**: description of the upgrade package functions.
    **Value length**: a maximum of 1,024 characters
  packages.[N].custom_info
    string    **Parameter description**: custom information pushed to the device. After the upgrade package is added and an upgrade task is created, the IoT platform delivers the custom information to the device when delivering an upgrade notification to the device.
    **Value length**: a maximum of 4,096 characters
  packages.[N].create_time
    string    Time when the software/firmware package is uploaded to the IoT platform. The parameter value is in the format of yyyyMMdd'T'HHmmss'Z'.
  page.count
    integer    Total number of records that meet the query conditions.
  page.marker
    string    ID of the last record in this query, which can be used in the next query.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "packages": [
    {
      "app_id": "61f7e74d036aca5be29e1ed4",
      "create_time": "20230211T121212Z",
      "custom_info": "Updated the XX function and fixed the XXXX issue.",
      "description": "package for version V1.0 and V1.1",
      "package_id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
      "package_type": "firmwarePackage",
      "product_id": "5ba24f5ebbe8f56f5a14f605",
      "support_source_versions": [
        "V1.0",
        "V1.1"
      ],
      "version": "V2.0"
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
