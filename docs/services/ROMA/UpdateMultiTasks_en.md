# UpdateMultiTasks

Modify a combined task.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/fdi/instances/{{instance_id}}/multi-tasks/{{task_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --task_id
    required    string    path    Task ID, the unique identifier of a task.
  --operation_types.[N]
    required    array<string>    body    Operation type to be supported. You can select multiple operation types. At least one of the following operation types must be selected:
     - INSERT
     - UPDATE
     - DELETE
  --repulling_snapshot
    required    boolean    body    Whether to synchronize existing data. This parameter is valid only when you edit a task.
  --description
    optional    string    body    Description.
  --task_tag
    optional    string    body    Task tag, which can contain only letters, digits, hyphens (-), and underscores (_).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA UpdateMultiTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA UpdateMultiTasks --skeleton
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
    "repulling_snapshot": false,
    "task_tag": "fdi_autotest"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA UpdateMultiTasks --cli-profile=profileName --cli-jsonInput=request.json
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
  "error_code": "FDI.3021",
  "error_msg": "One or more tasks do not exist."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
