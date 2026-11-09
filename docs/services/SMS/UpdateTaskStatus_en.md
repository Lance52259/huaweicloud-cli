# UpdateTaskStatus

This API is used to manage migration tasks, including starting, suspending, and synchronizing tasks, uploading logs, and deleting snapshot resources.

- Service: SMS (SMS)
- API Version: v3
- Request: `POST /v3/tasks/{{task_id}}/action`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --task_id
    required    string    path    The migration task ID.
  --operation
    required    string    body    Operation on the task.
    **start**
    **stop**
    **test**
    **cutover**: Start the target server.
    **clone_test**
    **restart**
    **network_check**
    **skip**: Skip the consistency verification subtask.
    **clear**: Clear snapshot resources.
    **migration_test**: Start the migration drill.
    **error_for_overspeed**: The task is automatically suspended due to overspeed.
  --is_need_consistency_check
    optional    boolean    body    Indicates whether consistency verification is enabled.
  --switch_hce
    optional    boolean    body    Whether to switch to HCE. Only Linux migration tasks are supported.
  --template_id
    optional    string    body    The template ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMS UpdateTaskStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMS UpdateTaskStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "is_need_consistency_check": true,
    "operation": "start",
    "switch_hce": true,
    "template_id": "string"
  },
  "path": {
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMS UpdateTaskStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    The management operation for the migration task succeeded.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "SMS.9004",
      "error_msg": "You do not have permission to perform action XXX on resource XXX."
    }
  ],
  "encoded_authorization_message": "XXXXXX",
  "error_code": "SMS.9004",
  "error_msg": "The current account does not have the permission to execute policy. You do not have permission to perform action XXX on resource XXX.",
  "error_param": [
    "You do not have permission to perform action XXX on resource XXX."
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
