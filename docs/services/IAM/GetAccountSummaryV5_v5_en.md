# GetAccountSummaryV5

This API is used to obtain the summary of the usage and quota of IAM entities in an account.

- Service: IAM (IAM)
- API Version: v5
- Request: `GET /v5/account-summary`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud IAM GetAccountSummaryV5/v5 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agencies": 50,
  "agencies_quota": 50,
  "attached_policies_per_agency_quota": 10,
  "attached_policies_per_group_quota": 10,
  "attached_policies_per_user_quota": 10,
  "groups": 34,
  "groups_quota": 500,
  "oidc_provider": 10,
  "oidc_provider_quota": 100,
  "policies": 133,
  "policies_quota": 1500,
  "policy_size_quota": 6144,
  "root_user_mfa_enabled": 0,
  "saml_provider": 10,
  "saml_provider_quota": 100,
  "users": 135,
  "users_quota": 500,
  "versions_per_policy_quota": 5
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
