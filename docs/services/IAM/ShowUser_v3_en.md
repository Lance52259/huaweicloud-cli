# ShowUser

This API can be used by the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to query the details about a specified IAM user or used by an IAM user to query their own details.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3.0/OS-USER/users/{{user_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --user_id
    required    string    path    IAM user ID. For details about how to obtain a user ID, see [Obtaining Account, IAM User, Group, Project, and Agency Information](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
```

## Examples

```bash
hcloud IAM ShowUser/v3 --cli-profile=profileName --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  user.enabled
    boolean    Enabling status of the IAM user. true (default value) indicates that the user is enabled. false indicates that the user is disabled.
  user.id
    string    IAM user ID.
  user.domain_id
    string    ID of the account to which the IAM user belongs.
  user.name
    string    IAM user name.
  user.links.self
    string    Resource link.
  user.links.previous
    string    Previous resource link.
  user.links.next
    string    Next resource link.
  user.xuser_id
    string    ID of the IAM user in the external system.
  user.xuser_type
    string    Type of the IAM user in the external system.
  user.areacode
    string    Country code.
  user.email
    string    Email address.
  user.phone
    string    Mobile number.
  user.pwd_status
    boolean    Password status. true means that the password needs to be changed, and false means that the password does not need to be changed.
  user.update_time
    string    Time when the IAM user was last updated.
  user.create_time
    string    Time when the IAM user was created.
  user.last_login_time
    string    Last login time of the IAM user.
  user.last_pwd_auth_time
    string    Last time the IAM user used a password for authentication.
  user.pwd_strength
    string    Password strength. The value can be low, middle, high, or none.
  user.is_domain_owner
    boolean    Indicates whether the IAM user is a root user.
  user.access_mode
    string    Access type of the IAM user.
  user.description
    string    Description of the IAM user.
  user.pwd_create_time
    string    Password create time of IAM User.
  user.modify_pwd_time
    string    Password modify time of IAM User.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "user": {
    "access_mode": "default",
    "areacode": "",
    "create_time": "2020-07-08 02:19:03.0",
    "description": "aaa",
    "domain_id": "086ba757f90089cf0fe5c000dbe7f4e0",
    "email": "",
    "enabled": true,
    "id": "093f75808b8089ba1f6dc000c7cac021",
    "is_domain_owner": false,
    "last_login_time": null,
    "last_pwd_auth_time": null,
    "links": {
      "next": null,
      "previous": null,
      "self": "https://iam.huaweicloud.com/v3.0/OS-USER/users/093f75808b8089ba1f6dc000c7cac021"
    },
    "name": "autotest1",
    "phone": "-",
    "pwd_status": false,
    "pwd_strength": "Strong",
    "update_time": null,
    "xuser_id": "",
    "xuser_type": ""
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
