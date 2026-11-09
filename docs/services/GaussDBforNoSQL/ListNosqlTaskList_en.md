# ListNosqlTaskList

This function is used to query scheduled tasks based on specified conditions.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/scheduled-jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_time
    optional    string    query    End time for creating a task, in the yyyy-mm-ddThh:mm:ssZ format. T indicates the start time, and Z indicates the time zone offset. For example, if the time zone offset is one hour, +0100 is displayed. If this parameter is not transferred, the current time is used by default.
  --instance_id
    optional    string    query    Instance ID. If this parameter is not specified, all instances that meet the search criteria are queried by default.
  --job_name
    optional    string    query    Task name. This parameter is left blank by default. The value can be:
    - REBOOT: Restart the instance.
    - RESIZE_FLAVOR: Change the CPU or memory of an instance.
    - UPGRADE_DATABASE: patch upgrade.
  --job_status
    optional    string    query    Task execution status. This parameter is left blank by default. The value can be:
    - Pending: The task is not executed.
    - Running: The task is being executed.
    - Completed: The task has been successfully executed.
    - Failed: The task fails to be executed. 
    - Canceled: The task is canceled.
  --limit
    optional    string    query    Number of records to be queried. If this parameter is not transferred, the default value 10 is used. The value ranges from 1 to 100.
  --offset
    optional    string    query    Index offset. The query starts from the next piece of data indexed by this parameter. The value is 0 by default.
  --start_time
    optional    string    query    Task creation time in the yyyy-mm-ddThh:mm:ssZ format. T indicates the start time, and Z indicates the time zone offset. For example, if the time zone offset is one hour, +0100 is displayed. If this parameter is not transferred, the time zone offset is seven days before the current time by default.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ListNosqlTaskList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ListNosqlTaskList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "instance_id": "value",
    "job_name": "value",
    "job_status": "value",
    "limit": "value",
    "offset": "value",
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforNoSQL ListNosqlTaskList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  schedules.[N]
    array<string>    Task details.
  total_count
    string    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "schedules": [
    {
      "create_time": "2019-05-26T10:41:14+0000",
      "datastore_type": "GaussDB(for Cassandra)",
      "end_time": "2019-05-26T12:51:14+0000",
      "instance_id": "8a6117ece8a0457a90060441fa372e8ein06",
      "instance_name": "gauss-nosql",
      "instance_status": "normal",
      "job_id": "56d3c1138dcf4f1da73b0170700c78d0",
      "job_name": "REBOOT",
      "job_status": "Pending",
      "start_time": "2019-05-26T12:41:14+0000"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
