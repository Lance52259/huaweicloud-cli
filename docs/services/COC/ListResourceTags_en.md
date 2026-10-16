# ListResourceTags

Query Resource Tags.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/resources/{{resource_id}}/tags`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resource_id
    required    string    path    view id.
```

## Examples

```bash
hcloud COC ListResourceTags --cli-profile=profileName --resource_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    label key.
  tags.[N].value
    string    label value.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "key": "string",
    "value": "string"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
