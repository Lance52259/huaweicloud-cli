# UpdateTokenPolicyV5

This API is used to modify the token policy of an account. The token policy controls whether tokens can be obtained for IAM users, agencies, and federated users under the account. (Unscoped tokens obtained through federated authentication are not affected).

- Service: IAM (IAM)
- API Version: v5
- Request: `PUT /v5/token-policy`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --token_enabled
    optional    boolean    body    Whether obtaining tokens is allowed. The default value is **true**. Setting this parameter to **false** forbids token obtaining for IAM users, agencies, and federated users under the account. (Unscoped tokens obtained through federated authentication are not affected.)
```

## Examples

```bash
hcloud IAM UpdateTokenPolicyV5/v5 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  token_policy.token_enabled
    boolean    Whether obtaining tokens is allowed. The default value is **true**. Setting this parameter to **false** forbids token obtaining for IAM users, agencies, and federated users under the account. (Unscoped tokens obtained through federated authentication are not affected.)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "token_policy": {
    "token_enabled": true
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
