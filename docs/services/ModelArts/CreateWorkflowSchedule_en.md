# CreateWorkflowSchedule

Create scheduled workflow scheduling.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/workflows/{{workflow_id}}/schedules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workflow_id
    required    string    path    Workflow ID.
  --action
    optional    string    body    Action. The value can only be run.
  --content.{*}
    optional    object    body    Content
  --created_at
    optional    string    body    Creation time.
  --enable
    optional    boolean    body    Scheduled workflow scheduling enabled.
  --policies.on_failure
    optional    string    body    Failed scheduled scheduling policy.
  --policies.on_running
    optional    string    body    Running scheduled scheduling policy.
  --type
    optional    string    body    Type. Only time is supported.
  --user_id
    optional    string    body    User ID.
  --uuid
    optional    string    body    UUID.
  --workflow_id
    optional    string    body    Workflow ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts CreateWorkflowSchedule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts CreateWorkflowSchedule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "string",
    "content": {
      "{*}": "value"
    },
    "created_at": "string",
    "enable": true,
    "policies": {
      "on_failure": "string",
      "on_running": "string"
    },
    "type": "string",
    "user_id": "string",
    "uuid": "string",
    "workflow_id": "string"
  },
  "path": {
    "project_id": "value",
    "workflow_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts CreateWorkflowSchedule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  type
    string    Type. Only time is supported.
  content.{*}
    object    Content
  action
    string    Action. The value can only be run.
  workflow_id
    string    Workflow ID.
  user_id
    string    User ID.
  enable
    boolean    Scheduled workflow scheduling enabled.
  uuid
    string    UUID.
  policies.on_failure
    string    Failed scheduled scheduling policy.
  policies.on_running
    string    Running scheduled scheduling policy.
  created_at
    string    Creation time.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "action": "run",
  "content": {
    "cron": "0 0 0 * * Thu",
    "method": "fixed"
  },
  "created_at": "2022-11-02T09:40:52.714656752+08:00",
  "enable": true,
  "policies": {
    "on_failure": "retry",
    "on_running": "cancel"
  },
  "type": "time",
  "user_id": "75540c679ab44074bc100022d8a4b204",
  "uuid": "fa4ac58e-088b-4fd7-ae8c-b36fee50f884",
  "workflow_id": "f1642618-43eb-4ab1-a0b1-9cc584182c60"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
