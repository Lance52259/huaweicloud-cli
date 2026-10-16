# UpdateLoginPolicyV5

This API is used to modify the account login policy.

- Service: IAM (IAM)
- API Version: v5
- Request: `PUT /v5/login-policy`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --allow_address_netmasks.[N].address_netmask
    optional    string    body    IP address or CIDR block, for example, **192.168.0.1/24**.
  --allow_address_netmasks.[N].description
    optional    string    body    Description. The value cannot contain the following special characters: @#%&<>\\$^*
  --allow_ip_ranges.[N].description
    optional    string    body    Description. The value cannot contain the following special characters: @#%&<>\\$^*
  --allow_ip_ranges.[N].ip_range
    optional    string    body    IP address range, for example, **0.0.0.0-255.255.255.255**
  --custom_info_for_login
    optional    string    body    Login information. The value cannot contain the following special characters: @#%&<>\\$^*
  --lockout_duration
    optional    integer    body    IAM user login lockout duration (minutes). The value range is [15,1440].
  --login_failed_times
    optional    integer    body    Number of unsuccessful login attempts to lock users out. Value range: [3,10].
  --period_with_login_failures
    optional    integer    body    Period (minutes) to count the number of unsuccessful login attempts. Value range: [15,60].
  --session_timeout
    optional    integer    body    Session timeout (minutes) that will apply if you or users created using your account do not perform any operations within a specific period. Value range: [15,1440].
  --show_recent_login_info
    optional    boolean    body    Indicates whether to display the last login information upon successful login.
  --user_validity_period
    optional    integer    body    If an IAM user does not log in within the specified validity period (days), the user is disabled. Value range: [0,240]. This parameter does not apply to the root user.
```

## Examples

1. Run `hcloud IAM UpdateLoginPolicyV5/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM UpdateLoginPolicyV5/v5 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "allow_address_netmasks": [
      {
        "address_netmask": "value",
        "description": "value"
      }
    ],
    "allow_ip_ranges": [
      {
        "description": "value",
        "ip_range": "value"
      }
    ],
    "custom_info_for_login": "value",
    "lockout_duration": 1,
    "login_failed_times": 1,
    "period_with_login_failures": 1,
    "session_timeout": 1,
    "show_recent_login_info": true,
    "user_validity_period": 1
  }
}
```

```bash
hcloud IAM UpdateLoginPolicyV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "login_policy": {
    "allow_address_netmasks": [
      {
        "address_netmask": "192.168.0.1/24",
        "description": "description"
      }
    ],
    "allow_ip_ranges": [
      {
        "description": "description",
        "ip_range": "0.0.0.0-255.255.255.255"
      }
    ],
    "custom_info_for_login": "info",
    "lockout_duration": 15,
    "login_failed_times": 5,
    "period_with_login_failures": 15,
    "session_timeout": 60,
    "show_recent_login_info": false,
    "user_validity_period": 0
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
