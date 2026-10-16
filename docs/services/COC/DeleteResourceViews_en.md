# DeleteResourceViews

Delete the cross-account resource management view in CMDB.

- Service: COC (COC)
- API Version: v1
- Request: `DELETE /v1/resource/views/{{id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --id
    required    string    path    view id.
```

## Examples

```bash
hcloud COC DeleteResourceViews --cli-profile=profileName --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    view id.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "686b63cb101fbf1cdab37803"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
