# DeleteNotifyPolicy

This API is used to delete a notification policy.

- Service: SMN (SMN)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/notifications/topics/{{topic_urn}}/notify-policy/{{notify_policy_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --notify_policy_id
    required    string    path    Specifies the notification policy ID.
  --topic_urn
    required    string    path    Specifies the resource identifier of the topic, which is unique. To obtain the resource identifier, see [Querying Topics](smn_api_51004.xml).
```

## Examples

```bash
hcloud SMN DeleteNotifyPolicy --cli-profile=profileName --project_id=value --notify_policy_id=value --topic_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  "request_id": "f6832d5dd17f4090b0e29c6f9a026b17"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
