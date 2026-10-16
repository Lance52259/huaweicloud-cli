# DeleteIcon

Delete custom icons based on the icon ID and the current VDC ID.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `DELETE /rest/product/v3.0/icons/{{icon_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates the language used when the operation is performed. The value can be zh-cn (Chinese) or en-us (English).
  --icon_id
    required    string    path    Indicates the icon ID.
```

## Examples

```bash
hcloud ManageOneSCHCS DeleteIcon --cli-profile=profileName --icon_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": true
}
```

## Common Error Codes

No built-in error code data for this service.
