# ShowWorkflowSubscription

This API is used to query details about the subscription information subscribed by a workflow.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/workflows/{{workflow_id}}/subscriptions/{{subscription_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --subscription_id
    required    string    path    Subscription ID of a workflow.
  --workflow_id
    required    string    path    Workflow ID.
```

## Examples

```bash
hcloud ModelArts ShowWorkflowSubscription --cli-profile=profileName --project_id=value --subscription_id=value --workflow_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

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

### Successful response example (HTTP 200)

```json
{
  "entity": "238947895793875835893490",
  "events": [
    "*:failed,completed",
    "job_step:stop"
  ],
  "topic_urns": [
    "fengbin26"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
