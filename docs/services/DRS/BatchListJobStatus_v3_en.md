# BatchListJobStatus

This API is used to query task statuses in batches by task ID.

- Service: DRS (DRS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/jobs/batch-status`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --jobs.[N]
    required    array<string>    body    Querying task details in batches.
  --page_req.cur_page
    optional    integer    body    Current page number, which cannot exceed the maximum number of pages.
  --page_req.per_page
    optional    integer    body    Number of items on each page. If this parameter is set to 0, all items are obtained.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS BatchListJobStatus/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS BatchListJobStatus/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "jobs": [
      {}
    ],
    "page_req": {
      "cur_page": 0,
      "per_page": 0
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS BatchListJobStatus/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].id
    string    Task ID.
  results.[N].status
    string    Specifies the job status.
    - CREATING: The task is being created.
    - CREATE_FAILED: The creation fails.
    - CONFIGURATION: being configured
    - STARTJOBING: starting
    - WAITING_FOR_START: The task is waiting to be started.
    - START_JOB_FAILED: The startup fails.
    - PAUSING: suspended
    - FULL_TRANSFER_STARTED: full start (initialization in DR scenarios)
    - FULL_TRANSFER_FAILED: full failure (initialization failure in DR scenarios)
    - FULL_TRANSFER_COMPLETE: full completion. In the DR scenario, the initialization is complete.
    - INCRE_TRANSFER_STARTED: Incremental backup starts. In DR scenarios, the value is DR.
    - INCRE_TRANSFER_FAILED: The incremental backup fails. In the DR scenario, the DR is abnormal.
    - RELEASE_RESOURCE_STARTED: The task is being stopped.
    - RELEASE_RESOURCE_FAILED: Stop task failed.
    - RELEASE_RESOURCE_COMPLETE: The task is stopped.
    - REBUILD_NODE_STARTED: The fault is being rectified.
    - REBUILD_NODE_FAILED: The fault fails to be rectified.
    - CHANGE_JOB_STARTED: The task is being changed.
    - CHANGE_JOB_FAILED: Change task failed.
    - DELETED: The task is deleted.
    - CHILD_TRANSFER_STARTING: The subtask is being started.
    - CHILD_TRANSFER_STARTED: The subtask is being migrated.
    - CHILD_TRANSFER_COMPLETE: The subtask migration is complete.
    - CHILD_TRANSFER_FAILED: Failed to edit the subtask.
    - RELEASE_CHILD_TRANSFER_STARTED: The subtask is being edited.
    - RELEASE_CHILD_TRANSFER_COMPLETE: The subtask has been edited.
    - NODE_UPGRADE_START: The upgrade starts.
    - NODE_UPGRADE_COMPLETE: The upgrade is complete.
    - NODE_UPGRADE_FAILED: The upgrade fails.
  results.[N].error_code
    string    Error code.
  results.[N].error_message
    string    Error message.
  count
    integer    Returned tasks.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "results": [
    {
      "id": "9a470239-2308-4bb5-a6bc-1040402fjb21",
      "status": "INCRE_TRANSFER_STARTED"
    },
    {
      "id": "dc67695a-ee3e-49b8-a022-a099bd81jb21",
      "status": "INCRE_TRANSFER_FAILED"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
