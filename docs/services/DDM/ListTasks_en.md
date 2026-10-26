# ListTasks

Query Task List

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_time
    required    number    query    End Time
  --start_time
    required    number    query    Start Time
  --limit
    optional    integer    query    query
  --offset
    optional    integer    query    offset
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM ListTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM ListTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "limit": 1,
    "offset": 1,
    "start_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDM ListTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  jobs
    array    jobs
  jobs.created_time
    string    create time
  jobs.database_name
    string    database name
  jobs.end_time
    string    end time
  jobs.fail_reason
    string    fail reason
  jobs.id
    string    id
  jobs.instance_id
    string    instance id
  jobs.instance_name
    string    instance name。
  jobs.name
    string    name
  jobs.operations
    array    jobs
  jobs.process
    string    process
  jobs.status
    string    status
  limit
    integer    Page Size.
  offset
    integer    Pagination Offset.
  total
    integer    Total Count.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
    {
      "created_time": "string",
      "database_name": "string",
      "end_time": "string",
      "fail_reason": "string",
      "id": "string",
      "instance_id": "string",
      "instance_name": "string",
      "name": "string",
      "operations": [
        "string"
      ],
      "process": "string",
      "status": "string"
    }
  ],
  "limit": 0,
  "offset": 0,
  "total": 0
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
