# ShowSecretFunctionTemplates

Obtains the secret rotation function template.

- Service: CSMS (CSMS)
- API Version: v1
- Request: `GET /v1/csms/function-templates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --secret_sub_type
    required    string    query    Secret rotation account type.
    - SingleUser: round robin in single-user mode
    - MultiUser: round robin in dual-user mode
  --secret_type
    required    string    query    Secret type
  --engine
    optional    string    query    Specifies the database type. This parameter is mandatory when the credential type is RDS-FG. The value can be mysql, postgresql, or sqlserver. Other credential types are not supported.
```

## Examples

```bash
hcloud CSMS ShowSecretFunctionTemplates --cli-profile=profileName --secret_sub_type=value --secret_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  function_templates
    string    Secret rotation function template.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "function_templates": "xxxxxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
