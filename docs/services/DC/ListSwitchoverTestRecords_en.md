# ListSwitchoverTestRecords

This API is used to query the switchover test record list. Only the records whose **operate_status** is **COMPLETE** are displayed.

- Service: DC (DC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/dcaas/switchover-test`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fields
    optional    array    query    Specifies the list of fields to be displayed.
  --limit
    optional    integer    query    Specifies the number of records returned on each page.
    Value range: 1 to 2000
  --marker
    optional    string    query    Specifies the ID of the last resource record on the previous page. If this parameter is left blank, the first page is queried.
    This parameter must be used together with **limit**.
  --resource_id
    optional    array    query    Specifies the resource ID used for querying switchover test records.
  --sort_dir
    optional    array    query    Specifies the sorting order of returned results. There are two options: **asc** (default) and **desc**.
  --sort_key
    optional    string    query    Specifies the sorting field.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC ListSwitchoverTestRecords --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC ListSwitchoverTestRecords --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "fields": [
      "value1"
    ],
    "limit": 10,
    "marker": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
    "resource_id": [
      "value1"
    ],
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "id"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC ListSwitchoverTestRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID.
  switchover_test_records.[N].id
    string    Specifies the unique ID of the switchover test record.
  switchover_test_records.[N].tenant_id
    string    Specifies the tenant ID.
  switchover_test_records.[N].resource_id
    string    Specifies the ID of the resource on which the switchover test is to be performed.
  switchover_test_records.[N].resource_type
    string    Specifies the type of the resource on which the switchover test is to be performed.
  switchover_test_records.[N].operation
    string    Specifies whether to perform a switchover test. Value options: **shutdown** and **undo_shutdown**
  switchover_test_records.[N].start_time
    string    Specifies the start time of the switchover test. The UTC time format is *yyyy-MM-ddTHH:mm:ss.SSSZ*.
  switchover_test_records.[N].end_time
    string    Specifies the end time of the switchover test. The UTC time format is *yyyy-MM-ddTHH:mm:ss.SSSZ*.
  switchover_test_records.[N].operate_status
    string    Specifies the switchover test status.
    
    - **STARTING**: initial status
    - **INPROGRESS**: delivering configuration
    - **COMPLETE**: configuration delivered
    - **ERROR**: Configuration delivery failed
  page_info.previous_marker
    string    Specifies the marker of the previous page. The value is the resource UUID.
  page_info.current_count
    integer    Specifies the number of resources in the current list.
  page_info.next_marker
    string    Specifies the marker of the next page. The value is the resource UUID. If the value is empty, the resource is on the last page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "bb154519fb167f99cdb01b7b9995ad14",
  "switchover_test_records": [
    {
      "end_time": "2023-10-10T10:41:23.000Z",
      "id": "862d61f1-d9ea-4093-ba0e-2b8d415e3ab3",
      "operate_status": "COMPLETE",
      "operation": "shutdown",
      "resource_id": "d0b3329c-0063-470c-b1dc-657656b2e540",
      "resource_type": "virtual_interface",
      "start_time": "2023-10-10T10:41:23.000Z",
      "tenant_id": "de58f033eb664102ba85e4a5db473ca5"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
