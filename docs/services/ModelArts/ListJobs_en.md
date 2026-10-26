# ListJobs

This API is used to obtain the jobs of the current user.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Maximum number of records on each page. If this parameter is left blank, 100 records are returned by default. A maximum of 500 records are allowed on each page.
  --name
    optional    string    query    Name of the associated resource. This parameter is used together with **resource**.
  --offset
    optional    integer    query    Offset of the pagination query. This parameter is left blank when the first page is queried.
  --resource
    optional    string    query    Type of the resource associated with the job. Options:
    - **pools**: resource pool
  --since
    optional    integer    query    Start time of the query, in milliseconds. By default, the query starts from 30 days ago.
  --type
    optional    string    query    Task type. Options:
    - **replace-node**: faulty node replacement task
    - **reboot-node**: node restart task
    - **reset-nodes**: node reset task
  --until
    optional    integer    query    End time of the query, in milliseconds. The current time is used by default.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "resource": "value",
    "since": 1,
    "type": "value",
    "until": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number of results.
  items.[N].startTimestamp
    integer    Time when a job starts to be processed, in milliseconds.
  items.[N].endTimestamp
    integer    Job end time, in milliseconds.
  items.[N].jobId
    string    Task ID.
  items.[N].jobName
    string    Task name.
  items.[N].involvedObjects
    string    Resources associated with a job, for example, resource pool description.
  items.[N].inputs
    string    Job input parameters.
  items.[N].phase
    string    Job status. Options:
    - **Running**: The job is running.
    - **Success**: The task has been executed.
    - **Failed**: The task failed to be executed.
  items.[N].suspend
    boolean    Indicates whether the job is suspended.
  items.[N].type
    string    Job type.
  items.[N].conditions
    string    Job execution process information.
  items.[N].message
    string    Execution information returned when a job fails to be executed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 22,
  "items": [
    {
      "conditions": "[{\"type\":\"Complete\",\"status\":\"True\",\"lastTransitionTime\":\"2025-09-15T11:31:31Z\",\"reason\":\"Success\",\"message\":\"reboot progress: total: 1, completed: 1, rebooting: 0, failed: 0\"}]",
      "endTimestamp": 1757935891000,
      "inputs": "[{\"name\":\"PoolName\",\"value\":\"pool-b15e-6f5da086876d4cd084d36f8bd3346036\"},{\"name\":\"NodeName\",\"value\":\"os-node-created-4n6s7\"}]",
      "involvedObjects": "[{\"kind\":\"Pool\",\"name\":\"pool-b15e-6f5da086876d4cd084d36f8bd3346036\",\"uid\":\"df88e877-08fa-44ab-9f0c-2926c4814ea2\",\"apiVersion\":\"os.modelarts.huaweicloud/v1\",\"resourceVersion\":\"1804287231\"}]",
      "jobId": "8777d6bc-fee5-4c47-b46d-884189898ecb",
      "jobName": "reboot-node-pool-b15e-6f5da086876d4cd084d36f8bd3346036-tbl97",
      "phase": "Success",
      "startTimestamp": 1757935854000,
      "type": "reboot-node"
    },
    {
      "conditions": "[{\"type\":\"Complete\",\"status\":\"False\",\"lastTransitionTime\":\"2025-09-15T11:13:22Z\",\"reason\":\"Failed\",\"message\":\"reboot progress: total: 1, completed: 0, rebooting: 0, failed: 1, failedNodes[os-node-created-62g8b: duration must between 900 seconds(15 minutes) and 43200 seconds(12 hours)]\"}]",
      "endTimestamp": 1757934803000,
      "inputs": "[{\"name\":\"PoolName\",\"value\":\"pool-b15e-6f5da086876d4cd084d36f8bd3346036\"},{\"name\":\"NodeName\",\"value\":\"os-node-created-62g8b\"}]",
      "involvedObjects": "[{\"kind\":\"Pool\",\"name\":\"pool-b15e-6f5da086876d4cd084d36f8bd3346036\",\"uid\":\"df88e877-08fa-44ab-9f0c-2926c4814ea2\",\"apiVersion\":\"os.modelarts.huaweicloud/v1\",\"resourceVersion\":\"1804282251\"}]",
      "jobId": "52cf3c70-4e3a-4a28-8e03-3ce075482a0c",
      "jobName": "reboot-node-pool-b15e-6f5da086876d4cd084d36f8bd3346036-mn4vh",
      "message": "os-node-created-62g8b: duration must between 900 seconds(15 minutes) and 43200 seconds(12 hours)",
      "phase": "Failed",
      "startTimestamp": 1757934802000,
      "type": "reboot-node"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
