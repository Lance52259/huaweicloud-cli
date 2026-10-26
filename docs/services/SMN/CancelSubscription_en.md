# CancelSubscription

This API is used to delete a specified subscription.

- Service: SMN (SMN)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/notifications/subscriptions/{{subscription_urn}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --subscription_urn
    required    string    path    Specifies the resource identifier of the subscriber, which is unique. To obtain the resource identifier, see [Query Subscriptions](ListSubscriptions.xml).
```

## Examples

```bash
hcloud SMN CancelSubscription --cli-profile=profileName --project_id=value --subscription_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID, which is unique.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
