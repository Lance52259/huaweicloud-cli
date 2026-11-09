# CreateMultiTasks

Create a composite task.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/fdi/instances/{{instance_id}}/multi-tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --operation_types.[N]
    required    array<string>    body    Operation type to be supported. You can select multiple operation types. At least one of the following operation types must be selected:
     - INSERT
     - UPDATE
     - DELETE
  --task_name
    required    string    body    Task name. The value contains 3 to 100 characters, consisting of only letters, digits, periods (.), underscores (_), and hyphens (-). The value must start with a letter or digit.
  --description
    optional    string    body    Description.
  --source_app_id
    optional    string    body    ID of the integration application to which the source data source belongs.
  --target_app_id
    optional    string    body    ID of the integration application to which the destination data source belongs.
  --task_id
    optional    string    body    Task ID. This parameter can be left empty.
  --task_tag
    optional    string    body    Task tag, which can contain only letters, digits, hyphens (-), and underscores (_).
  --task_type
    optional    string    body    Task type. Currently, composite tasks support only real-time tasks.
     - REALTIME (real-time)
     - TIMING (scheduled)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA CreateMultiTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA CreateMultiTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "crate task",
    "operation_types": [
      {}
    ],
    "source_app_id": "eaaa8ad0-f967-416a-ab73-d995ef656e89",
    "target_app_id": "eaaa8ad0-f967-416a-ab73-d995ef656e89",
    "task_id": "5b481c5c8e564ee4a301577e31d95159",
    "task_name": "fdi_task_v2mysql-tomysql",
    "task_tag": "fdi_autotest",
    "task_type": "REALTIME"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA CreateMultiTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Task ID. This parameter can be left empty.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "FDI.3150",
  "error_msg": "The task list is empty."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "FDI.3083",
  "error_msg": "One or more scheduled tasks are not configured with scheduled plans."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
