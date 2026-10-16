# CreateWorkflowSubscriptions

Add the message subscription function for the workflow. When an event subscribed to by a workflow occurs, a notification is generated.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/workflows/{{workflow_id}}/subscriptions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workflow_id
    required    string    path    Workflow ID.
  --topic_urns.[N]
    required    array<string>    body    Topic you have subscribed to.
  --created_at
    optional    string    body    Creation time.
  --entity
    optional    string    body    Subscription entity.
  --events.[N]
    optional    array<string>    body    Events you have subscribed to.
  --subscription_id
    optional    string    body    Unique subscription ID. It is automatically generated when a subscription is created.
```

## Examples

1. Run `hcloud ModelArts CreateWorkflowSubscriptions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts CreateWorkflowSubscriptions --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "created_at": "value",
    "entity": "value",
    "events": [
      {}
    ],
    "subscription_id": "value",
    "topic_urns": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "workflow_id": "value"
  }
}
```

```bash
hcloud ModelArts CreateWorkflowSubscriptions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  created_at
    string    Creation time.
  subscription_id
    string    Unique subscription ID. It is automatically generated when a subscription is created.
  topic_urns.[N]
    array<string>    Topic you have subscribed to.
  entity
    string    Subscription entity.
  events.[N]
    array<string>    Events you have subscribed to.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "created_at": "2022-11-24T17:30:48.958322+08:00",
  "entity": "238947895793875835893490",
  "events": [
    "*:failed,completed",
    "job_step:stop"
  ],
  "subscription_id": "42e8a77a-512e-4d0e-a56e-4b003db82577",
  "topic_urns": [
    "fengbin26"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
