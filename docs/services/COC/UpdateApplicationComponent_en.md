# UpdateApplicationComponent

Update Component.

- Service: COC (COC)
- API Version: v1
- Request: `PUT /v1/components/{{id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --id
    required    string    path    Group ID.
  --name
    required    string    body    The name of the modified component.
```

## Examples

```bash
hcloud COC UpdateApplicationComponent --cli-profile=profileName --id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    The ID of the modified component.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "684253b595d8c70ed2bac127"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
