# ListGcbResourceTags

This API is used to query a global connection bandwidth tag in an account.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/gcb/{{resource_id}}/tags`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resource_id
    required    string    path    Unique identifier of a resource.
```

## Examples

```bash
hcloud CC ListGcbResourceTags/v3 --cli-profile=profileName --resource_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "d6bf8eeb1f2b6e503e88f3dc3024c7e7",
  "tags": [
    {
      "key": "DEV",
      "value": "DEV1"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
