# ListImageSubJobs

Queries the execution status of an asynchronous subtask. If **sub_job_ids** is not empty, **offset** and **limit** do not take effect.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/image-server-sub-jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_type
    required    string    query    Task type.
    * **CREATE_SERVER**: creating an image instance
    * **CREATE_SERVER_IMAGE**: creating an image
    * **DELETE_SERVER**: deleting an image instance
  --job_id
    optional    string    query    Job ID.
  --limit
    optional    integer    query    Number of records to be queried. The value ranges from 1 to 100. The default value is **10**.
  --offset
    optional    integer    query    Query offset. The default value is **0**.
  --status
    optional    string    query    Job status. Options:
    **WAITING**
    **RUNNING**
    **SUCCESS**
    **FAILED**
    **ABNORMAL**
    **ROLLBACK**
    **ABORTING**: cancel.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp ListImageSubJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListImageSubJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "job_id": "value",
    "job_type": "value",
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp ListImageSubJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
  items.[N].id
    string    Subtask ID.
  items.[N].job_type
    string    Task type.
    * **CREATE_SERVER**: creating an image instance
    * **CREATE_SERVER_IMAGE**: creating an image
    * **DELETE_SERVER**: deleting an image instance
  items.[N].job_resource_info.resource_id
    string    Resource ID.
  items.[N].job_resource_info.resource_name
    string    Product name or operated resource name.
  items.[N].begin_time
    string    Task creation time.
  items.[N].end_time
    string    Job end time.
  items.[N].status
    string    Task status:
    **WAITING**: waiting for execution
    **RUNNING**: running
    **SUCCESS**: successful
    **FAILED**: failed
    **ABNORMAL**: abnormal
    **ROLLBACK**: rolling back
    **ABORTING**: being terminated
  items.[N].job_execute_info.error_code
    string    Error code of a failed task.
  items.[N].job_execute_info.error_message
    string    Task failure cause.
  items.[N].project_id
    string    Project ID.
  items.[N].job_id
    string    Job ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "items": [
    {
      "begin_time": "2022-03-07T10:40:43.858Z",
      "end_time": "2022-03-07T10:40:43.858Z",
      "id": "1",
      "job_execute_info": {
        "error_code": "WKS.00129901",
        "error_message": "The service is now unavailable to process the request."
      },
      "job_id": "1",
      "job_resource_info": {
        "resource_id": "a1a1245-xxxx123d-1425af14",
        "resource_name": "Image test"
      },
      "job_type": "CREATE_SERVER",
      "project_id": "325f2346-xxxx123d-1425af14",
      "status": "WAITING"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
