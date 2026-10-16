# ListResourceTags

This API is used to query tags attached to the specified resource.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `GET /v1/organizations/{{resource_type}}/tags`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resource_type
    required    string    path    Resource type. It can be organizations:policies, organizations:ous, organizations:accounts, or organizations:roots.
```

## Examples

```bash
hcloud Organizations ListResourceTags --cli-profile=profileName --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "key1",
      "values": [
        "value1",
        "velua2"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
