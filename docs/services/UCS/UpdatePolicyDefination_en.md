# UpdatePolicyDefination

This API is used to update a policy definition.

- Service: UCS (UCS)
- API Version: v1
- Request: `PUT /v1/policydefinitions/{{policydefinitionid}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --policydefinitionid
    required    string    path    Policy definition ID
  --tag
    optional    string    body    Tags. Use semicolons (;) to separate tags.
```

## Examples

```bash
hcloud UCS UpdatePolicyDefination --cli-profile=profileName --policydefinitionid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
