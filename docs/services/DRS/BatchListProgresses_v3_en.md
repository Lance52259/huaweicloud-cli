# BatchListProgresses

This API is used to query the full progress and incremental delay information in batches based on the task ID.

- Service: DRS (DRS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/jobs/batch-progress`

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
    required    array<string>    body    Response body for querying task progress in batches.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS BatchListProgresses/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS BatchListProgresses/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "jobs": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS BatchListProgresses/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number.
  results.[N].job_id
    string    Task ID.
  results.[N].progress
    string    Migration percentage.
  results.[N].incre_trans_delay
    string    Incremental migration delay. Unit: s
  results.[N].incre_trans_delay_millis
    string    Incremental migration delay. Unit: ms
  results.[N].task_mode
    string    Migration type.
    - FULL_TRANS: full migration
    - INCR_TRANS: incremental migration
    - FULL_INCR_TRANS: full+incremental migration
  results.[N].transfer_status
    string    Task status.
    **CREATING**: The task is being created. **CREATE_FAILED**: The task failed to be created. **CONFIGURATION**: The task is being configured. **WAITING_FOR_START**: The task is waiting for starting. **RELEASE_RESOURCE_COMPLETE**: The task is completed. **DELETED**: The task is deleted. **INCRE_TRANSFER_STARTED**: The incremental migration is in progress. **INCRE_TRANSFER_FAILED**: The incremental migration failed. **FULL_TRANSFER_STARTED**: The full migration is in progress. **FULL_TRANSFER_COMPLETE**: The full migration is completed. **PAUSING**: The task is paused. **FULL_TRANSFER_FAILED**: The full migration failed.
  results.[N].process_time
    string    Migration time in timestamp format.
  results.[N].remaining_time
    string    Expected remaining time.
  results.[N].progress_map.{*}.completed
    string    Progress.
  results.[N].progress_map.{*}.remaining_time
    string    Expected remaining time.
  results.[N].error_code
    string    Error code.
  results.[N].error_msg
    string    Error message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "results": [
    {
      "incre_trans_delay": "0",
      "job_id": "8d0e8e36-a618-490d-8a46-8c61ac9jb502",
      "process_time": "1608274919000",
      "progress": "100",
      "remaining_time": "0",
      "task_mode": "FULL_INCR_TRANS",
      "transfer_status": "INCRE_TRANSFER_STARTED"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
