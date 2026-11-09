# ShowJobDetail

This API is used to obtain job details.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cas/jobs/{{job_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    Job ID.
  --desc
    optional    string    query    Whether query results are displayed in descending order. true indicates desc (descending order), and false indicates asc (ascending order).
  --instance_id
    optional    string    query    Component instance ID.
  --limit
    optional    integer    query    Number of records to be queried. This parameter is used for pagination query.
  --offset
    optional    integer    query    Offset. This parameter is used for pagination query.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ServiceStage ShowJobDetail/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ServiceStage ShowJobDetail/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "desc": "value",
    "instance_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ServiceStage ShowJobDetail/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_count
    integer    Number of tasks.
  job.CREATED_BY
    string    Creator.
  job.EXECUTION_STATUS
    string    Execution status.
  job.JOB_DESC
    string    Job description.
  job.JOB_ID
    string    Job ID.
  job.JOB_NAME
    string    Job name.
  job.JOB_TYPE
    string    Type.
  job.ORDER_ID
    string    Order ID.
  job.PROJECT_ID
    string    Tenant's project ID.
  job.SERVICE_INSTANCE_ID
    string    Instance ID.
  tasks.[N].CREATED_AT
    string    Creation time.
  tasks.[N].LAST_HEALTH_CHECK
    string    Health check time
  tasks.[N].MESSAGES
    string    Message.
  tasks.[N].OWNER_ID
    string    Creator ID.
  tasks.[N].TASK_ID
    string    Task ID.
  tasks.[N].TASK_INDEX
    integer    Task index.
  tasks.[N].TASK_NAME
    string    Task name.
  tasks.[N].TASK_STATUS
    string    The task status.
  tasks.[N].TASK_TYPE
    string    Task type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job": {
    "CREATED_BY": "string",
    "EXECUTION_STATUS": "RUNNING",
    "JOB_DESC": "string",
    "JOB_ID": "string",
    "JOB_NAME": "string",
    "JOB_TYPE": "string",
    "ORDER_ID": "string",
    "PROJECT_ID": "string",
    "SERVICE_INSTANCE_ID": "string"
  },
  "task_count": 0,
  "tasks": [
    {
      "CREATED_AT": "string",
      "LAST_HEALTH_CHECK": "string",
      "MESSAGES": "string",
      "OWNER_ID": "string",
      "TASK_ID": "string",
      "TASK_INDEX": 0,
      "TASK_NAME": "string",
      "TASK_STATUS": "RUNNING",
      "TASK_TYPE": "string"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
