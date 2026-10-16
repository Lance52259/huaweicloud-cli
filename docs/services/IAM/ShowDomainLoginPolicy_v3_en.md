# ShowDomainLoginPolicy

This API is used to query the login authentication policy.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3.0/OS-SECURITYPOLICY/domains/{{domain_id}}/login-policy`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID. For details about how to obtain the account ID, see [Obtaining Account, IAM User, Group, Project, and Agency Information](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
```

## Examples

```bash
hcloud IAM ShowDomainLoginPolicy/v3 --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  login_policy.account_validity_period
    integer    Validity period (days) to disable users if they have not logged in within the period.
  login_policy.custom_info_for_login
    string    Custom information that will be displayed upon successful login.
  login_policy.lockout_duration
    integer    Duration (minutes) to lock users out.
  login_policy.login_failed_times
    integer    Number of unsuccessful login attempts to lock users out.
  login_policy.period_with_login_failures
    integer    Period (minutes) to count the number of unsuccessful login attempts.
  login_policy.session_timeout
    integer    Session timeout (minutes) that will apply if you or users created using your account do not perform any operations within a specific period.
  login_policy.show_recent_login_info
    boolean    Indicates whether to display last login information upon successful login.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "login_policy": {
    "account_validity_period": 99,
    "custom_info_for_login": "",
    "lockout_duration": 15,
    "login_failed_times": 3,
    "period_with_login_failures": 15,
    "session_timeout": 16,
    "show_recent_login_info": true
  }
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "IAM.0002",
  "error_msg": "You are not authorized to perform the requested action."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "IAM.0004",
  "error_msg": "Could not find %(target)s: %(target_id)s."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "IAM.0006",
  "error_msg": "An unexpected error prevented the server from fulfilling your request."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
