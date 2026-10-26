# ListAllTodoTasks

The administrator queries all to-do lists.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/todo/v1.0/all-todos`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English).
  --limit
    optional    string    query    Indicates the maximum number of data records displayed on each page during a pagination query. The value ranges from 1 to 50. The default value is 10.
  --object_type
    optional    string    query    Object type. order indicates the order type, workorder indicates the work order type.
  --scope_key
    optional    string    query    Specifies the domain scope key. all indicates the all visible scope, domain indicates the tenant scope, and user indicates the user scope. The default value is all.
  --scope_value
    optional    string    query    Specifies the domain scope value. The maximum length is 36. When scope_key is all, the value of scope_value is fixed to all. When scope_key is domain, the value of scope_value is domain_id of the corresponding tenant. When scope_key is user, the value of scope_value is user_id of the corresponding user. The default value is all.
  --search_key
    optional    string    query    Fuzzy match field. name indicates the to-do name, creator_name indicates the name of the to-do applicant, and object_id indicates the ID of the to-do object.
  --search_words
    optional    string    query    Fuzzy matching content. The maximum length is 128. This parameter is used together with search_key to transfer the content to be matched.
  --service_type
    optional    string    query    Task type, including order and work order. The maximum length is 64.
  --sort_dir
    optional    string    query    Sorting direction. Asc indicates ascending order, and desc indicates descending order.
  --sort_key
    optional    string    query    Sorting field. Create_time indicates the application time, task_create_time indicates the arrival time, update_time indicates the processing time, and stay_time indicates the stay duration.
  --start
    optional    string    query    Indicates the start value for a pagination query. The value ranges from 0 to 999999999.The default value is 0.
  --status
    optional    string    query    Task status. The options are as follows: handling: to be processed; completed: processed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListAllTodoTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListAllTodoTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": "value",
    "object_type": "value",
    "scope_key": "value",
    "scope_value": "value",
    "search_key": "value",
    "search_words": "value",
    "service_type": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListAllTodoTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "todos": [
    {
      "create_time": "1728873327111",
      "creator_name": "bss_admin",
      "detail_uri": "/moserviceaccesswebsite/#/userCenter/manager/approvalDetail?orderId=b6e088bd-b4a9-4c7e-b108-4b4410ba4d98\u0026objectId=20241014023523589937422\u0026operateType=modify\u0026status=approving\u0026currentStepId=1\u0026userStatus=approving\u0026objectType=order\u0026task_id=b6e088bd-b4a9-4c7e-b108-4b4410ba4d98\u0026has_parameter=0\u0026serviceType=VDC",
      "handle_parameter": "b6e088bd-b4a9-4c7e-b108-4b4410ba4d98",
      "handle_type": "SimpleApproval",
      "handle_unique_key": null,
      "handle_uri": "/moserviceaccesswebsite/#/userCenter/manager/approvalDetail?orderId=b6e088bd-b4a9-4c7e-b108-4b4410ba4d98\u0026objectId=20241014023523589937422\u0026operateType=modify\u0026status=approving\u0026currentStepId=1\u0026userStatus=approving\u0026objectType=order\u0026task_id=b6e088bd-b4a9-4c7e-b108-4b4410ba4d98\u0026has_parameter=0\u0026serviceType=VDC",
      "handler_id": "c0ced4d972dc48e09143e68d119c5b71",
      "handler_name": "approval_admin",
      "id": "ce86bca1-2891-4785-89d1-da525735fb03",
      "name": "VDC Quota_L1",
      "name_en": "VDC Quotas_L1",
      "object_id": "20241014023523589937422",
      "object_type": "order",
      "organization_id": "3579b96854474651b171aac69e88e9b3",
      "service_type": "modify",
      "service_type_name": "modifyResource（order）",
      "source_system": "sc",
      "status": "handling",
      "task_create_time": "1728873327379",
      "task_id": "1",
      "task_stay_time": "3715453206",
      "update_time": null
    }
  ],
  "total": 27
}
```

## Common Error Codes

No built-in error code data for this service.
