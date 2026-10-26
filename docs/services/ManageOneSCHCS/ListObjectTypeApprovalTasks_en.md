# ListObjectTypeApprovalTasks

Query the approval task list of a specific approval object.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/approval/v3.0/tasks/object/{{object_type}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --object_type
    required    string    path    Indicates the type of the approval object. The value can contain 1 to 64 characters.
  --applicant_name
    optional    string    query    Indicates the name of an applicant, which can contain 1 to 128 characters.
  --end_time
    optional    string    query    Indicates the end value of approval task creation time (UTC), in millisecond.
  --limit
    optional    string    query    Indicates the maximum number of data records displayed on each page during a pagination query. The value ranges from 1 to 50. The default value is 10.
  --object_id
    optional    string    query    Indicates the ID of the approval object. The value can contain 1 to 36 characters.
  --operate_type
    optional    string    query    Indicates the operation type of the approval task. The value can contain 1 to 64 characters.
  --service_type
    optional    string    query    Indicates the service type corresponding to the approval task. The value can contain 1 to 36 characters.
  --sort_dir
    optional    string    query    Indicates the sorting criterion. The value can be asc (ascending order) or desc (descending order).
  --sort_key
    optional    string    query    Indicates the sorting field.
  --start
    optional    string    query    Indicates the start value for a pagination query. The value ranges from 0 to 1000000.The default value is 0.
  --start_time
    optional    string    query    Indicates the start value of approval task creation time (UTC), in millisecond.
  --status
    optional    string    query    Indicates the status of the approval task. The value can be approving and Approved.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListObjectTypeApprovalTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListObjectTypeApprovalTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "object_type": "value"
  },
  "query": {
    "applicant_name": "value",
    "end_time": "value",
    "limit": "value",
    "object_id": "value",
    "operate_type": "value",
    "service_type": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value",
    "start_time": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListObjectTypeApprovalTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "server_time": "2022-02-12 02:17:10.857",
  "tasks": [
    {
      "applicant_id": "dce9409e633149568d166c407e4f480d",
      "applicant_name": "xxx_admin",
      "approval_parameter_mode": "",
      "attachment_params": "",
      "create_time": 1739156129921,
      "current_handler_id": "9322beef0fe44f82845dd1963ac00891",
      "current_handler_name": "bss_admin",
      "current_step_id": 1,
      "current_task_ids": "c5589a6a-bec8-4267-b1f9-85e33b446133",
      "id": "9f4e14d6-adee-4993-9f61-577c7752fdb6",
      "last_approv_time": 1739156129921,
      "object_id": "20250210025529627421778",
      "object_type": "order",
      "operate_type": "modify",
      "process_engine_task_id": "20250210105529900743",
      "process_id": "72561291-6fb7-427a-8181-2e74fa84f554",
      "process_instance_id": "b7a9c314-af0b-425a-969f-336d7e518358",
      "process_type": "custom",
      "region_id": "0",
      "service_type": "vdc",
      "status": "approving",
      "task_define_ids": "Activity_0nddgl2"
    }
  ],
  "total": 90
}
```

## Common Error Codes

No built-in error code data for this service.
