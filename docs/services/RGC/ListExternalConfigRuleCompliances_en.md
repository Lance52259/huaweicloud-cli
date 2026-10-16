# ListExternalConfigRuleCompliances

This API is used to query the compliance of the external Config rules for enrolled accounts.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/governance/managed-accounts/{{managed_account_id}}/external-config-rule-compliances`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --managed_account_id
    required    string    path    ID of an enrolled account.
```

## Examples

```bash
hcloud RGC ListExternalConfigRuleCompliances --cli-profile=profileName --managed_account_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "account_id": "string",
  "config_rule_compliances": [
    {
      "control_id": "string",
      "rule_name": "string",
      "status": "string"
    }
  ]
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
