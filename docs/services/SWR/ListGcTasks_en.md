# ListGcTasks

Querying the List of Artifact Cleanup Tasks

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/system/gc`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise repository instance ID
  --limit
    optional    integer    query    Number of entries for pagination. The default value is 10, and the maximum value is 100
  --marker
    optional    string    query    Query marker for pagination. Use the next_marker value returned from the previous API call. The default value queries from the first data entry. **Note: The marker and limit parameters must be used together.**
  --status
    optional    string    query    Task status. Success: completed, Stopped: stopped, Running: cleaning, Pending: queued, Error: failed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ListGcTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListGcTasks --skeleton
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
    "marker": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ListGcTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  page_info.next_marker
    string    The starting marker for the next pagination query. If this value is not returned, it indicates that all data has been queried.
  tasks.[N].id
    integer    GC task ID.
  tasks.[N].job_name
    string    GC task name.
  tasks.[N].job_kind
    string    Task type. MANUAL: manual execution, SCHEDULE: scheduled execution.
  tasks.[N].job_parameters.delete_untagged
    boolean    Whether to delete artifacts without tags. The default value is false, which means artifacts without tags are not deleted.
  tasks.[N].job_parameters.workers
    integer    Number of workers for parallel execution of artifact cleanup tasks. Minimum value is 1, maximum value is 5.
  tasks.[N].job_parameters.dry_run
    boolean    Whether to simulate task execution. The default value is false, which means non-simulation execution.
  tasks.[N].job_parameters.purged_blobs
    integer    Number of image layers cleaned.
  tasks.[N].job_parameters.purged_manifests
    integer    Number of image manifests cleaned.
  tasks.[N].job_parameters.freed_space
    integer    Size of freed image storage space (in bytes).
  tasks.[N].job_status
    string    GC task status. Success: completed, Stopped: stopped, Running: cleaning, Pending: queued, Error: failed.
  tasks.[N].creation_time
    string    GC task creation time.
  tasks.[N].update_time
    string    GC task update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"page_info\": {\n    \"next_marker\": \"eyJpZCI6MTIzNH0=\"\n  },\n  \"tasks\": [\n    {\n      \"id\": 1001,\n      \"job_name\": \"daily-gc-task\",\n      \"job_kind\": \"SCHEDULE\",\n      \"job_parameters\": {\"delete_untagged\":true,\"dry_run\":true,\"workers\":3}\",\n      \"job_status\": \"Success\",\n      \"creation_time\": \"2024-01-20T10:00:00Z\",\n      \"update_time\": \"2024-01-26T02:30:15Z\"\n    }\n  ]\n}"
```
### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
