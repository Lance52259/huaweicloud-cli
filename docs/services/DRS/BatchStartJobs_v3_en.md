# BatchStartJobs

This API is used to start real-time migration, synchronization, and disaster recovery tasks in batches.

- Service: DRS (DRS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/jobs/batch-starting`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --jobs.[N].job_id
    required    string    body    Task ID.
  --jobs.[N].is_auto_create_compare
    optional    boolean    body    Whether to automatically create a comparison task when the task is complete. If this parameter is left blank, the default value **true** is used.
  --jobs.[N].is_only_init_task
    optional    boolean    body    Specifies whether to initialize a task only. This function is available only to whitelisted users. To use this function, you need to submit a service ticket.
  --jobs.[N].start_time
    optional    string    body    Task start time. The timestamp is accurate to milliseconds, for example, 1679966489593. If the value is empty, the task is started immediately.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS BatchStartJobs/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS BatchStartJobs/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "jobs": [
      {
        "is_auto_create_compare": true,
        "is_only_init_task": true,
        "job_id": "string",
        "start_time": "1608188903063"
      }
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
hcloud DRS BatchStartJobs/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  results.[N].id
    string    Task ID.
  results.[N].status
    string    Status.
  results.[N].error_code
    string    Error code.
  results.[N].error_msg
    string    Error message.
  count
    integer    Total records.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "count": 1,
  "results": [
    {
      "id": "140b5236-88ad-43c8-811c-1268453jb101",
      "status": "success"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
