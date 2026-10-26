# ListScheduledTask

Get ScheduledTask infos

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/schedule/task`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --approve_status
    optional    string    query    Approval Status(PENDING,REJECTED,PASSED)
  --associated_task_type
    optional    string    query    Task Type(CUSTOMIZATION,COMMUNAL)
  --created_by
    optional    string    query    Creator
  --enterprise_project_id
    optional    string    query    Enterprise Project Id
  --last_execution_end_time
    optional    integer    query    Query end time of the last execution time
  --last_execution_start_time
    optional    integer    query    Query start time of the last execution time
  --last_execution_status
    optional    string    query    Latest Execution Status(READY,PROCESSING,ABNORMAL,FINISHED,PAUSED,CANCELED)
  --limit
    optional    integer    query    Number per page
  --marker
    optional    string    query    ID of the last record on the previous page
  --offset
    optional    integer    query    Pagination Pointer
  --region_id
    optional    string    query    region
  --resource_id
    optional    string    query    Resource ID
  --reviewer
    optional    string    query    Reviewer ID
  --reviewer_user_name
    optional    string    query    Reviewer Name
  --risk_level
    optional    string    query    Risk Level
  --scheduled_type
    optional    string    query    Timing Type(ONCE,PERIODIC,CRON)
  --task_id
    optional    string    query    Task Id
  --task_name
    optional    string    query    Task Name
  --task_type
    optional    string    query    Reference Task Type(SCRIPT,RUNBOOK)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ListScheduledTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListScheduledTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "approve_status": "value",
    "associated_task_type": "value",
    "created_by": "value",
    "enterprise_project_id": "value",
    "last_execution_end_time": 1,
    "last_execution_start_time": 1,
    "last_execution_status": "value",
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "region_id": "value",
    "resource_id": "value",
    "reviewer": "value",
    "reviewer_user_name": "value",
    "risk_level": "value",
    "scheduled_type": "value",
    "task_id": "value",
    "task_name": "value",
    "task_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ListScheduledTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number of scheduled task
  next_maker
    string    Next starting point
  scheduled_tasks.[N].id
    string    Task ID
  scheduled_tasks.[N].enterprise_project_id
    string    Enterprise Project Id
  scheduled_tasks.[N].name
    string    Task Name
  scheduled_tasks.[N].scheduled_type
    string    Scheduled Type
  scheduled_tasks.[N].task_type
    string    Reference Task Type
  scheduled_tasks.[N].associated_task_type
    string    Associated Task Type
  scheduled_tasks.[N].risk_level
    string    Risk Level
  scheduled_tasks.[N].created_by
    string    Creator
  scheduled_tasks.[N].update_by
    string    Modified By
  scheduled_tasks.[N].created_user_name
    string    Creator Name
  scheduled_tasks.[N].reviewer
    string    Reviewer
  scheduled_tasks.[N].reviewer_user_name
    string    Reviewer Name
  scheduled_tasks.[N].approve_status
    object    Approve Status
  scheduled_tasks.[N].last_execution_time
    integer    Latest execution timestamp
  scheduled_tasks.[N].last_execution_status
    string    Recent execution status
  scheduled_tasks.[N].execution_count
    integer    Execution frequency
  scheduled_tasks.[N].enabled
    boolean    Enabled or Not
  scheduled_tasks.[N].created_time
    integer    Create time
  scheduled_tasks.[N].modified_time
    integer    Update time
  scheduled_tasks.[N].region_id
    string    Region
  scheduled_tasks.[N].associated_task_name
    string    Script/Job Name
  scheduled_tasks.[N].associated_task_name_en
    string    Script/Job Name(English)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "next_maker": "string",
  "scheduled_tasks": [
    {
      "approve_status": {},
      "associated_task_name": "string",
      "associated_task_name_en": "string",
      "associated_task_type": "string",
      "created_by": "string",
      "created_time": 0,
      "created_user_name": "string",
      "enabled": true,
      "enterprise_project_id": "string",
      "execution_count": 0,
      "id": "string",
      "last_execution_status": "string",
      "last_execution_time": 0,
      "modified_time": 0,
      "name": "string",
      "region_id": "string",
      "reviewer": "string",
      "reviewer_user_name": "string",
      "risk_level": "string",
      "scheduled_type": "string",
      "task_type": "string",
      "update_by": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
