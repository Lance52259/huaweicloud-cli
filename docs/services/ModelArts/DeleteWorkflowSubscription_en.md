# DeleteWorkflowSubscription

This interface is used to delete a subscribed message subscription.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `DELETE /v2/{{project_id}}/workflows/{{workflow_id}}/subscriptions/{{subscription_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
hcloud ModelArts DeleteWorkflowSubscription --cli-profile=profileName --project_id=value --subscription_id=value --workflow_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
