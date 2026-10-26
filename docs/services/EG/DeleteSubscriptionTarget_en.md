# DeleteSubscriptionTarget

This API is used to delete the target of an event subscription.

- Service: EG (EG)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/subscriptions/{{subscription_id}}/targets/{{target_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --subscription_id
    required    string    path    ID of the event subscription.
  --target_id
    required    string    path    ID of the event subscription target.
  --enterprise_project_id
    optional    string    query    ID of an enterprise project used for creating a subscription.
```

## Examples

```bash
hcloud EG DeleteSubscriptionTarget --cli-profile=profileName --project_id=value --subscription_id=value --target_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
