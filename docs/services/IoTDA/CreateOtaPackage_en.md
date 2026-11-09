# CreateOtaPackage

This API is used to create an OBS object associated with an upgrade package.
To use this API, grant IoTDA instances the permission to access OBS and the KMS Administrator permissions. On the [[IAM console](https://console.huaweicloud.com/iam/?locale=en-us#/iam)](tag:hws)[[IAM console](https://console-intl.huaweicloud.com/iam/?locale=en-us#/iam)](tag:hws_hk), choose **Agencies**, locate the **iotda_admin_trust** agency, and grant **KMS Administrator** and **OBS OperateAccess** permissions to the agency.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/ota-upgrades/packages`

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
    required    string    body    **Parameter description**: resource space ID. If you have multiple resource spaces, you can use this parameter to specify the resource space that the upgrade package to create will belong to.
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --package_type
    required    string    body    **Parameter description**: type of the upgrade package.
    **Options**: For a software package, set this parameter to **softwarePackage**. For a firmware package, set this parameter to **firmwarePackage**.For a module package, set this parameter to **modulePackage**.
  --product_id
    required    string    body    **Parameter description**: unique ID of the product associated with the device. The value is allocated by the platform after the product is created. For details, see [[Creating a Product](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0050.html)](tag:hws)[[Creating a Product](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0050.html)](tag:hws_hk).
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --version
    required    string    body    **Parameter description**: version number of the upgrade package.
    **Value**: The value can contain a maximum of 256 characters. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
  --custom_info
    optional    string    body    **Parameter description**: custom information pushed to the device. After the upgrade package is added and an upgrade task is created, the IoT platform delivers the custom information to the device when delivering an upgrade notification to the device.
    **Value length**: a maximum of 4,096 characters
  --description
    optional    string    body    **Parameter description**: description of the upgrade package functions.
    **Value length**: a maximum of 1,024 characters
  --file_location.obs_location.bucket_name
    optional    string    body    **Parameter description**: OBS bucket name.
    **Value**: The value can contain 3 to 63 characters. Only lowercase letters, digits, hyphens (-), and periods (.) are allowed.
  --file_location.obs_location.object_key
    optional    string    body    **Parameter description**: OBS object name (including the folder path).
    **Value length**: a maximum of 1,024 characters
  --file_location.obs_location.region_name
    optional    string    body    **Parameter description**: OBS region. You can obtain the service endpoint from [[Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?OBS)](tag:hws)[[Regions and Endpoints](https://developer.huaweicloud.com/intl/en-us/endpoint?OBS)](tag:hws_hk).
    **Value**: The value can contain a maximum of 256 characters. Only letters, digits, and hyphens (-) are allowed.
  --file_location.obs_location.sign
    optional    string    body    -
  --file_location.obs_location.sign_method
    optional    string    body    **Parameters**
    **Value**: Only SHA-256 is supported. If no value is carried, SHA-256 is used by default.
  --module_name
    optional    string    body    **Parameter description**: OTA module name, which is unique under the product and cannot be changed. This parameter is supported when **package_type** is set to **modulePackage**.
    **Value**: The value can contain up to 64 characters. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
  --support_source_versions.[N]
    optional    array<string>    body    **Parameter description**: list of source versions that support the upgrade of this version package. Up to 20 source versions are supported.
    **Value**: A source version number can contain only letters, digits, underscores (_), hyphens (-), and periods (.).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA CreateOtaPackage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA CreateOtaPackage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_id": "61f7e74d036aca5be29e1ed4",
    "custom_info": "Updated the XX function and fixed the XXXX issue.",
    "description": "package for version V1.0 and V1.1",
    "file_location": {
      "obs_location": {
        "bucket_name": "abc",
        "object_key": "bbb/upgrade.bin",
        "region_name": "cn-north-4",
        "sign": "595124473f866b033dfa1f7e831c8c99a12f6143f392dfa996a819010842c99d",
        "sign_method": "SHA256"
      }
    },
    "module_name": "MCU",
    "package_type": "firmwarePackage",
    "product_id": "5ba24f5ebbe8f56f5a14f605",
    "support_source_versions": [
      {}
    ],
    "version": "V2.0"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA CreateOtaPackage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  package_id
    string    **Parameter description**: upgrade package ID, which uniquely identifies an upgrade package. The value is allocated by the IoT platform.
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, and hyphens (-) are allowed.
  app_id
    string    **Parameter description**: resource space ID.
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  package_type
    string    **Parameter description**: type of the upgrade package.
    **Options**: For a software package, set this parameter to **softwarePackage**. For a firmware package, set this parameter to **firmwarePackage**.
  product_id
    string    **Parameter description**: unique ID of the product associated with the device. The value is allocated by the platform after the product is created. For details, see [[Creating a Product](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0050.html)](tag:hws)[[Creating a Product](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0050.html)](tag:hws_hk).
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  product_name
    string    Product name associated with the device.
  module_name
    string    **Parameter description**: OTA module name, which is unique under the product and cannot be changed.
    **Value**: The value can contain up to 64 characters. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
  version
    string    **Parameter description**: version number of the upgrade package.
    **Value**: The value can contain a maximum of 256 characters. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
  support_source_versions.[N]
    array<string>    **Parameter description**: list of source versions that support the upgrade of this version package. Up to 20 source versions are supported.
    **Value**: A source version number can contain only letters, digits, underscores (_), hyphens (-), and periods (.).
  description
    string    **Parameter description**: description of the upgrade package functions.
    **Value length**: a maximum of 1,024 characters
  custom_info
    string    **Parameter description**: custom information pushed to the device. After the upgrade package is added and an upgrade task is created, the IoT platform delivers the custom information to the device when delivering an upgrade notification to the device.
    **Value length**: a maximum of 4,096 characters
  create_time
    string    Time when the software/firmware package is uploaded to the IoT platform. The parameter value is in the format of yyyyMMdd'T'HHmmss'Z'.
  file_location.obs_location.region_name
    string    **Parameter description**: OBS region. You can obtain the service endpoint from [[Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?OBS)](tag:hws)[[Regions and Endpoints](https://developer.huaweicloud.com/intl/en-us/endpoint?OBS)](tag:hws_hk).
    **Value**: The value can contain a maximum of 256 characters. Only letters, digits, and hyphens (-) are allowed.
  file_location.obs_location.bucket_name
    string    **Parameter description**: OBS bucket name.
    **Value**: The value can contain 3 to 63 characters. Only lowercase letters, digits, hyphens (-), and periods (.) are allowed.
  file_location.obs_location.object_key
    string    **Parameter description**: OBS object name (including the folder path).
    **Value length**: a maximum of 1,024 characters
  file_location.obs_location.sign_method
    string    **Parameters**
    **Value**: Only SHA-256 is supported. If no value is carried, SHA-256 is used by default.
  file_location.obs_location.sign
    string    -
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "app_id": "61f7e74d036aca5be29e1ed4",
  "create_time": "20230211T121212Z",
  "custom_info": "Updated the XX function and fixed the XXXX issue.",
  "description": "package for version V1.0 and V1.1",
  "file_location": {
    "obs_location": {
      "bucket_name": "abc",
      "object_key": "bbb/upgrade.bin",
      "region_name": "cn-north-4"
    }
  },
  "package_id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
  "package_type": "firmwarePackage",
  "product_id": "5ba24f5ebbe8f56f5a14f605",
  "support_source_versions": [
    "V1.0",
    "V1.1"
  ],
  "version": "V2.0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
