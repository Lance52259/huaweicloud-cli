# UpdateDomainLoginPolicy

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to modify the login authentication policy.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `PUT /v3.0/OS-SECURITYPOLICY/domains/{{domain_id}}/login-policy`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID. For details about how to obtain the account ID, see [Obtaining the Account ID](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --login_policy.account_validity_period
    optional    integer    body    Validity period (days) to disable users if they have not logged in within the period. Value range: 0–240.
  --login_policy.custom_info_for_login
    optional    string    body    Custom information that will be displayed upon successful login.
  --login_policy.lockout_duration
    optional    integer    body    Duration (minutes) to lock users out. Value range: 15–30.
  --login_policy.login_failed_times
    optional    integer    body    Number of unsuccessful login attempts to lock users out. Value range: 3–10.
  --login_policy.period_with_login_failures
    optional    integer    body    Period (minutes) to count the number of unsuccessful login attempts. Value range: 15–60.
  --login_policy.session_timeout
    optional    integer    body    Session timeout (minutes) that will apply if you or users created using your account do not perform any operations within a specific period. Value range: 15–1440.
  --login_policy.show_recent_login_info
    optional    boolean    body    Indicates whether to display last login information upon successful login. The value can be true or false.
```

## Examples

1. Run `hcloud IAM UpdateDomainLoginPolicy/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM UpdateDomainLoginPolicy/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "login_policy": {
      "account_validity_period": 1,
      "custom_info_for_login": "value",
      "lockout_duration": 1,
      "login_failed_times": 1,
      "period_with_login_failures": 1,
      "session_timeout": 1,
      "show_recent_login_info": true
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud IAM UpdateDomainLoginPolicy/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
### Error response example (HTTP 400)

```json
{
  "error_code": "IAM.0072",
  "error_msg": "'%(key)s' is a required property."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "IAM.0002",
  "error_msg": "You are not authorized to perform the requested action."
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
