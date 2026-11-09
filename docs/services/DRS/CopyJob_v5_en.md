# CopyJob

This API allows you to clone the configuration of existing synchronization tasks.

- Service: DRS (DRS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/jobs/clone`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    body    ID of the task to be cloned.
  --name
    required    string    body    Name of a clone task. - The name must contain 4 to 50 characters and start with a letter. It can contain only letters, digits, hyphens (-), and underscores (_). The task name must be unique.
  --task_version
    optional    string    body    Task version number. The value is 2.0 for new UX tasks. By default, this parameter is left empty, indicating that an old task is cloned.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS CopyJob/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS CopyJob/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "job_id": "5d31bf53-1f58-4576-bb90-a0b56d4jb201",
    "name": "DRS-8733-copy",
    "task_version": 2
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS CopyJob/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  id
    string    Task ID.
  name
    string    Task name.
  status
    string    Task status.
  create_time
    string    Task creation time.
  is_clone_job
    string    Whether a task is a clone task.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "create_time": "2022-11-07T16:15:18Z",
  "id": "c7debc9c-8e09-4a5d-8dd6-cc44f78jb20r",
  "is_clone_job": true,
  "name": "DRS-1234",
  "status": "CREATING"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
