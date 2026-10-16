# DeleteKmsKey

This API is used to delete the key bound to a topic.

- Service: SMN (SMN)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/notifications/topics/{{topic_urn}}/kms/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    The ID of the resource that has been bound to the key.
  --topic_urn
    required    string    path    Unique resource identifier of a topic. To obtain the resource identifier, see [Querying Topics](smn_api_51004.xml).
```

## Examples

```bash
hcloud SMN DeleteKmsKey --cli-profile=profileName --project_id=value --id=value --topic_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    The unique request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "8d26f183dbb0436cb74634c0867a051b"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SMN.00013056",
  "error_msg": "The kms key id is not available.",
  "request_id": "e1e39d73d4d6409998fffc846b7e8850"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
