# ListAutoExpireScanTasks

This API is used to query the list of expired key scan tasks.

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/scan-expire-keys-tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --limit
    optional    integer    query    Number of records displayed per page.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  --status
    optional    string    query    Status of the expired key scan task.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DCS ListAutoExpireScanTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DCS ListAutoExpireScanTasks --skeleton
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
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DCS ListAutoExpireScanTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instance_id
    string    Instance ID.
  count
    integer    Total number of records.
  records.[N].id
    string    Task execution record ID. (This ID corresponds to the task ID in the parameter for querying big key or hot key analysis details.)
  records.[N].status
    string    Analysis task status.
  records.[N].scan_type
    string    Analysis mode.
  records.[N].created_at
    string    Time when an analysis task is created. The format is "2020-06-15T02:21:18.669Z".
  records.[N].started_at
    string    Time when an analysis task started. The format is "2020-06-15T02:21:18.669Z".
  records.[N].finished_at
    string    Time when an analysis task ended. The format is "2020-06-15T02:21:18.669Z".
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "instance_id": "5f9057b5-c330-4ee2-8138-7e69896eeec3",
  "records": [
    {
      "created_at": "2020-06-15T02:21:18.669Z",
      "finished_at": "2020-06-15T02:21:25.588Z",
      "id": "858ee14c-2271-4489-8b82-7bda7459ae3e",
      "scan_type": "manual",
      "started_at": "2020-06-15T02:21:23.534Z",
      "status": "success"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DCS.4818",
  "error_msg": "Do not support auto expire scan."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
