# CreateExportTask

This API is used by an application to create a resource export task.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/export-tasks`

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
  --resource_condition
    required    object    body    Resource filter criteria. The value is in JSON format and contains key-value pairs. When *resource_type* is set to **BatchTask**, set key to *task_id* and value to *task_id* of **BatchTask** (*task_id* is obtained from the batch task API).
  --resource_type
    required    string    body    Type of the resource to be exported. Currently, only the batch task export type (**BatchTask**) is supported.
  --app_id
    optional    string    body    Application ID. This parameter is optional and is used in the scenario where old platform users have multiple applications. If you have multiple applications and need to use this API, this parameter must be carried to specify the application to which the created rule belongs. Otherwise, an error message is displayed. If you do not want to specify this parameter, contact Huawei technical support to merge your applications.
  --app_type
    optional    string    body    Application scope of the tenant rule. The default value is **GLOBAL**. Options:
    - **GLOBAL**: The rule takes effect for all resources under the tenant.
    - **APP**: The rule takes effect for all resources under the application. If *app_id* is specified, the rule takes effect in the scope specified by *app_id*. If *app_id* is not specified, the rule takes effect in the scope of **defaultApp**.
  --export_format
    optional    string    body    The export format currently supports only XLS, which is the default. (The downloaded file is compressed as a ZIP archive with a **.zip** extension, while the export format refers to the content file type.)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA CreateExportTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA CreateExportTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
    "app_type": "GLOBAL",
    "export_format": "xls",
    "resource_condition": {
      "task_id": "5f433ce0c24389024365fdfa"
    },
    "resource_type": "BatchTask"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA CreateExportTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  export_task_id
    string    Unique ID of an export task.
  resource_type
    string    Type of the resource to be exported. Currently, only the batch task export type (**BatchTask**) is supported.
  resource_condition
    object    Resource filter criteria. The value is in JSON format and contains key-value pairs. When *resource_type* is set to **BatchTask**, set key to *task_id* and value to *task_id* of **BatchTask** (*task_id* is obtained from the batch task API).
  export_format
    string    Export format. Currently, only the XLS format is supported.
  status
    string    Task status. Options: **Processing**, **Success**, and **Failed**.
  export_count
    integer    Number of exported resources.
  progress
    integer    Progress of an export task. **Range**: 1 to 100 (complete).
  create_time
    string    Time when the product is created in the platform. The format is yyyy-MM-dd'T'HH:mm:ss.SSS'Z', for example, **2020-08-12T12:12:12.333Z**.
  end_time
    string    End time of the export task. The format is yyyy-MM-dd'T'HH:mm:ss.SSS'Z', for example, **2020-08-12T12:12:12.333Z**.
  app_type
    string    Application scope of the tenant rule. The default value is **GLOBAL**. Options:
    - **GLOBAL**: The rule takes effect for all resources under the tenant.
    - **APP**: The rule takes effect for all resources under the application. If *app_id* is specified, the rule takes effect in the scope specified by *app_id*. If *app_id* is not specified, the rule takes effect in the scope of **defaultApp**.
  app_id
    string    Application ID. This parameter is optional and is used in the scenario where old platform users have multiple applications. If you have multiple applications and need to use this API, this parameter must be carried to specify the application to which the created rule belongs. Otherwise, an error message is displayed. If you do not want to specify this parameter, contact Huawei technical support to merge your applications.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "app_id": "string",
  "app_type": "string",
  "create_time": "2020-08-12T12:12:12.333Z",
  "end_time": "2020-08-12T12:12:12.333Z",
  "export_count": 10000,
  "export_format": "xls",
  "export_task_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
  "progress": "98,",
  "resource_condition": {
    "task_id": "32822e5744a45ede319d2c50"
  },
  "resource_type": "BatchTask",
  "status": "Processing"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
