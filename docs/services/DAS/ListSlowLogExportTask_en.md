# ListSlowLogExportTask

get slow log export task list

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/slow-log/get-slow-log-export-task-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --cur_page
    optional    integer    query    Page number
  --export_type
    optional    string    query    export type, value range: slowsql, slowsqldetails
  --per_page
    optional    integer    query    Number of records per page
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListSlowLogExportTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListSlowLogExportTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "cur_page": 1,
    "export_type": "value",
    "per_page": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListSlowLogExportTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total count
  task_list.[N].task_id
    integer    Task ID
  task_list.[N].instance_id
    string    Instance ID
  task_list.[N].task_status
    integer    Task status
  task_list.[N].create_at
    integer    task creation time (Unix timestamp), unit: milliseconds
  task_list.[N].start_time
    integer    task start time (Unix timestamp), unit: milliseconds
  task_list.[N].end_time
    integer    task end time (Unix timestamp), unit: milliseconds
  task_list.[N].download_url
    string    download URL
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_list": [
    {
      "create_at": 0,
      "download_url": "string",
      "end_time": 0,
      "instance_id": "string",
      "start_time": 0,
      "task_id": 0,
      "task_status": 0
    }
  ],
  "total": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
