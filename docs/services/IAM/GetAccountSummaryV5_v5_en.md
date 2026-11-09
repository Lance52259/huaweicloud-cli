# GetAccountSummaryV5

This API is used to obtain the summary of the usage and quota of IAM entities in an account.

- Service: IAM (IAM)
- API Version: v5
- Request: `GET /v5/account-summary`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud IAM GetAccountSummaryV5/v5 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  attached_policies_per_agency_quota
    integer    Maximum number of identity policies that can be attached to an agency or trust agency.
  attached_policies_per_group_quota
    integer    Maximum number of identity policies that can be attached to a group.
  attached_policies_per_user_quota
    integer    Maximum number of identity policies that can be attached to an IAM user.
  policies_quota
    integer    Maximum number of custom identity policies.
  policy_size_quota
    integer    Maximum characters in the policy documents of identity and trust policies, excluding spaces.
  versions_per_policy_quota
    integer    Maximum number of versions that can be retained for a custom identity policy at a time.
  policies
    integer    Number of custom identity policies created by the account.
  agencies
    integer    Total number of agencies and trust agencies created by the account.
  agencies_quota
    integer    Maximum number of agencies and trust agencies that can be created by the account.
  users
    integer    Number of IAM users created by the account, including the root user.
  users_quota
    integer    Maximum number of IAM users that can be created by the account, including the root user.
  groups
    integer    Number of groups created by the account.
  groups_quota
    integer    Maximum number of groups that can be created by the account.
  root_user_mfa_enabled
    integer    Number of enabled MFA devices bound to the root user.
  oidc_provider
    integer    Number of OIDC identity providers created by the account.
  oidc_provider_quota
    integer    Maximum number of OIDC identity providers that can be created by the account.
  saml_provider
    integer    Number of SAML identity providers created by the account.
  saml_provider_quota
    integer    Maximum number of SAML identity providers that can be created by the account.
```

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
