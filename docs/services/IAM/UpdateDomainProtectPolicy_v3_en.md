# UpdateDomainProtectPolicy

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to modify the operation protection policy.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `PUT /v3.0/OS-SECURITYPOLICY/domains/{{domain_id}}/protect-policy`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID. For details about how to obtain the account ID, see [Obtaining Account, IAM User, Group, Project, and Agency Information](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --protect_policy.operation_protection
    required    boolean    body    Indicates whether to enable operation protection. The value can be true or false.
  --protect_policy.admin_check
    optional    string    body    Indicates whether to specify personnel for verification.On indicates that the specified person is verified. The scene parameter is mandatory. Off indicates operator authentication.
  --protect_policy.allow_user.manage_accesskey
    optional    boolean    body    Indicates whether to allow sub-users to manage AKs. The value can be true or false.
  --protect_policy.allow_user.manage_email
    optional    boolean    body    Indicates whether a sub-user is allowed to modify the email address. The value can be true or false.
  --protect_policy.allow_user.manage_mobile
    optional    boolean    body    Indicates whether a sub-user is allowed to modify the phone number. The value can be true or false.
  --protect_policy.allow_user.manage_password
    optional    boolean    body    Indicates whether sub-users are allowed to change their passwords. The value can be true or false.
  --protect_policy.email
    optional    string    body    Action Protection verifies the specified email address.
  --protect_policy.mobile
    optional    string    body    Mobile number used for operation protection verification.
  --protect_policy.scene
    optional    string    body    Verification mode of specified personnel for operation protection. This parameter is mandatory when admin_check is set to on. The options are mobile and email.
```

## Examples

1. Run `hcloud IAM UpdateDomainProtectPolicy/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM UpdateDomainProtectPolicy/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "protect_policy": {
      "admin_check": "value",
      "allow_user": {
        "manage_accesskey": true,
        "manage_email": true,
        "manage_mobile": true,
        "manage_password": true
      },
      "email": "value",
      "mobile": "value",
      "operation_protection": true,
      "scene": "value"
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud IAM UpdateDomainProtectPolicy/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  protect_policy.allow_user.manage_accesskey
    boolean    Indicates whether to allow sub-users to manage AKs. The value can be true or false.
  protect_policy.allow_user.manage_email
    boolean    Indicates whether a sub-user is allowed to modify the email address. The value can be true or false.
  protect_policy.allow_user.manage_mobile
    boolean    Indicates whether a sub-user is allowed to modify the phone number. The value can be true or false.
  protect_policy.allow_user.manage_password
    boolean    Indicates whether sub-users are allowed to change their passwords. The value can be true or false.
  protect_policy.operation_protection
    boolean    Indicates whether to enable operation protection. The value can be true or false.
  protect_policy.admin_check
    string    Indicates whether to specify personnel for verification. On indicates that the specified person is verified. The scene parameter is mandatory. Off indicates operator authentication.
  protect_policy.scene
    string    Verification mode of specified personnel for operation protection. This parameter is mandatory when admin_check is set to on. The options are mobile and email.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "protect_policy": {
    "admin_check": "off",
    "allow_user": {
      "manage_accesskey": true,
      "manage_email": true,
      "manage_mobile": true,
      "manage_password": false
    },
    "operation_protection": true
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
  "error_code": "IAM.0003",
  "error_msg": "Policy doesn't allow %(actions)s to be performed."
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
