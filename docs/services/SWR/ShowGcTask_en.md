# ShowGcTask

Querying Details of an Artifact Cleanup Task

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/system/gc/{{gc_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --gc_id
    required    integer    path    Task ID
  --instance_id
    required    string    path    Enterprise repository instance ID
```

## Examples

```bash
hcloud SWR ShowGcTask --cli-profile=profileName --project_id=value --gc_id=1 --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    GC task ID.
  job_name
    string    GC task name.
  job_kind
    string    Task type. MANUAL: manual execution, SCHEDULE: scheduled execution.
  job_parameters.delete_untagged
    boolean    Whether to delete artifacts without tags. The default value is false, which means artifacts without tags are not deleted.
  job_parameters.workers
    integer    Number of workers for parallel execution of artifact cleanup tasks. Minimum value is 1, maximum value is 5.
  job_parameters.dry_run
    boolean    Whether to simulate task execution. The default value is false, which means non-simulation execution.
  job_parameters.purged_blobs
    integer    Number of image layers cleaned.
  job_parameters.purged_manifests
    integer    Number of image manifests cleaned.
  job_parameters.freed_space
    integer    Size of freed image storage space (in bytes).
  job_status
    string    GC task status. Success: completed, Stopped: stopped, Running: cleaning, Pending: queued, Error: failed.
  creation_time
    string    GC task creation time.
  update_time
    string    GC task update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"id\": 1001,\n  \"job_name\": \"daily-gc-task\",\n  \"job_kind\": \"SCHEDULE\",\n  \"job_parameters\": {\"delete_untagged\":true,\"dry_run\":true,\"workers\":3}\",\n  \"job_status\": \"Success\",\n  \"creation_time\": \"2024-01-20T10:00:00Z\",\n  \"update_time\": \"2024-01-26T02:30:15Z\"\n}"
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
