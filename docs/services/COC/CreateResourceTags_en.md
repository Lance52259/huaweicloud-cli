# CreateResourceTags

Add Resource Tag.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/resources/{{resource_id}}/tags`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --resource_id
    required    string    path    view id.
  --tags.[N].key
    required    string    body    label key.
  --tags.[N].value
    required    string    body    label value.
```

## Examples

```bash
hcloud COC CreateResourceTags --cli-profile=profileName --resource_id=value --tags.[N].key=value --tags.[N].value=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    Tag id.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "6805f787eac07d54601ab7d7"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
