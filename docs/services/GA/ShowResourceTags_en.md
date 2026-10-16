# ShowResourceTags

This API is used to query tags of a specific resource.

- Service: GA (GA)
- API Version: v1
- Request: `GET /v1/{{resource_type}}/{{resource_id}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resource_id
    required    string    path    Specifies the resource ID.
  --resource_type
    required    string    path    Resource type. Value range:
    - **ga-accelerators**: Global accelerators
    - **ga-listeners**: Listeners
```

## Examples

```bash
hcloud GA ShowResourceTags --cli-profile=profileName --resource_id=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9",
  "tags": [
    {
      "key": "tagKey",
      "value": "tagValue"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
