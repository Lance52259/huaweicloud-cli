# ListExportTasks

This API is used by an application to query the list of created export tasks.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/export-tasks`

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
  --resource_type
    required    string    query    Type of the source resource to be exported. The batch task export type (**BatchTask**) is supported.
  --app_id
    optional    string    query    Application ID. This optional parameter applies when *rule_id* is unspecified and *app_type* is set to **APP**. It enables compatibility for users with multiple applications by specifying which application's message subscription to query. Omitting this parameter in such cases will result in an error. If you do not want to specify this parameter, contact Huawei technical support to merge your applications.
  --app_type
    optional    string    query    Application scope of the tenant rule. The default value is **GLOBAL**. This parameter takes effect when *rule_id* is not specified. Options:- **GLOBAL**: The rule takes effect for all resources under the tenant.- **APP**: The rule takes effect for all resources under the application. If *app_id* is specified, the rule takes effect in the scope specified by *app_id*. If *app_id* is not specified, the rule takes effect in the scope of **defaultApp**.
  --limit
    optional    integer    query    Number of records to be displayed on each page. The value is an integer ranging from 1 to 50. The default value is **10**.
  --marker
    optional    string    query    ID of the last record in the previous query. The value is returned by the platform during the previous query. Records are queried in descending order of record IDs (the **marker** value). A newer record will have a larger ID. If **marker** is specified, only the records whose IDs are smaller than **marker** are queried. If **marker** is not specified, the query starts from the record with the largest ID, that is, the latest record. If all data needs to be queried in sequence, this parameter must be filled with the value of **marker** returned in the last query response each time.
  --offset
    optional    integer    query    If **offset** is set to *N*, the query starts from the *N+1* record after the last record in the previous query. The value is an integer ranging from 0 to 500. The default value is **0**. If **offset** is set to **0**, the output starts from the first record after the last record in the previous query. To ensure API performance, you can use this parameter together with **marker** to turn pages. For example, if there are 50 records on each page, you can directly specify **offset** to jump to the specified page within page 1 and 11. If you want to view records displayed on pages 12 to 22, you need to use the **marker** value returned on page 11 as the **marker** value for the next query.
  --resource_condition
    optional    string    query    Resource filter criteria. The value is in JSON format and contains key-value pairs. When *resource_type* is set to **BatchTask**, set key to *task_id* and value to *task_id* of **BatchTask** (*task_id* is obtained from the batch task API). When *app_type* is set to **APP**, the exported result is within the *app* scope. Otherwise, the export result is filtered at the tenant level.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA ListExportTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA ListExportTasks --skeleton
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
    "app_type": "value",
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "resource_condition": "value",
    "resource_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA ListExportTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  export_tasks.[N].export_task_id
    string    Unique ID of an export task.
  export_tasks.[N].resource_type
    string    Type of the resource to be exported. Currently, only the batch task export type (**BatchTask**) is supported.
  export_tasks.[N].resource_condition
    object    Resource filter criteria. The value is in JSON format and contains key-value pairs. When *resource_type* is set to **BatchTask**, set key to *task_id* and value to *task_id* of **BatchTask** (*task_id* is obtained from the batch task API).
  export_tasks.[N].export_format
    string    Export format. Currently, only the XLS format is supported.
  export_tasks.[N].status
    string    Task status. Options: **Processing**, **Success**, and **Failed**.
  export_tasks.[N].export_count
    integer    Number of exported resources.
  export_tasks.[N].progress
    integer    Progress of an export task. **Range**: 1 to 100 (complete).
  export_tasks.[N].create_time
    string    Time when the product is created in the platform. The format is yyyy-MM-dd'T'HH:mm:ss.SSS'Z', for example, **2020-08-12T12:12:12.333Z**.
  export_tasks.[N].end_time
    string    End time of the export task. The format is yyyy-MM-dd'T'HH:mm:ss.SSS'Z', for example, **2020-08-12T12:12:12.333Z**.
  export_tasks.[N].app_type
    string    Application scope of the tenant rule. The default value is **GLOBAL**. Options:
    - **GLOBAL**: The rule takes effect for all resources under the tenant.
    - **APP**: The rule takes effect for all resources under the application. If *app_id* is specified, the rule takes effect in the scope specified by *app_id*. If *app_id* is not specified, the rule takes effect in the scope of **defaultApp**.
  export_tasks.[N].app_id
    string    Application ID. This parameter is optional and is used in the scenario where old platform users have multiple applications. If you have multiple applications and need to use this API, this parameter must be carried to specify the application to which the created rule belongs. Otherwise, an error message is displayed. If you do not want to specify this parameter, contact Huawei technical support to merge your applications.
  page.count
    integer    Total number of records that meet the query conditions.
  page.marker
    string    ID of the last record in this query, which can be used in the next query.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "export_tasks": [
    {
      "app_id": "string",
      "app_type": "string",
      "create_time": "2020-08-12T12:12:12.333Z",
      "end_time": "2020-08-12T12:12:12.333Z",
      "export_count": 10000,
      "export_format": "xls",
      "export_task_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
      "progress": 98,
      "resource_condition": {
        "task_id": "32822e5744a45ede319d2c50"
      },
      "resource_type": "BatchTask",
      "status": "Processing"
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
