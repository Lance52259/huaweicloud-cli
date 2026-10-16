# KeystoneListUsersForGroupByAdmin

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to query the IAM users in a user group.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3/groups/{{group_id}}/users`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    string    path    User group ID. For details about how to obtain a user group ID, see [Obtaining a User Group ID](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
```

## Examples

```bash
hcloud IAM KeystoneListUsersForGroupByAdmin/v3 --cli-profile=profileName --group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  links.self
    string    Resource link.
  links.previous
    string    Previous resource link.
  links.next
    string    Next resource link.
  users.[N].pwd_status
    boolean    Password status. true means that the password needs to be changed, and false means that the password does not need to be changed.
  users.[N].domain_id
    string    ID of the account to which the IAM user belongs.
  users.[N].last_project_id
    string    ID of the project that the IAM user lastly accessed before exiting the system.
  users.[N].name
    string    IAM user name.
  users.[N].description
    string    Description of the IAM user.
  users.[N].password_expires_at
    string    UTC time when the password will expire. null indicates that the password has unlimited validity.
  users.[N].links.self
    string    Resource link.
  users.[N].links.previous
    string    Previous resource link.
  users.[N].links.next
    string    Next resource link.
  users.[N].id
    string    IAM user ID.
  users.[N].enabled
    boolean    Enabling status of the IAM user. true (default value) indicates that the user is enabled. false indicates that the user is disabled.
  users.[N].pwd_strength
    string    Password strength. The value can be high, mid, or low.
  users.[N].access_mode
    string    Access type of the IAM user.
     - default: programmatic access and management console access. This option is the default access type.
     - programmatic: programmatic access.
     - console: management console access.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iam.huaweicloud.com/v3/groups/07609e7eb200250a3f7dc003cb7a4e2d/users"
  },
  "users": [
    {
      "description": "--",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "enabled": true,
      "id": "07609fb9358010e21f7bc003751c7c32",
      "last_project_id": "065a7c66da0010992ff7c0031e5a5e7d",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.huaweicloud.com/v3/users/07609fb9358010e21f7bc003751c7c32"
      },
      "name": "IAMUserA",
      "password_expires_at": null,
      "pwd_status": true
    },
    {
      "description": "",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "enabled": true,
      "id": "076837351e80251c1f0fc003afe43c7e",
      "last_project_id": "065a7c66da0010992ff7c0031e5a5e7d",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.huaweicloud.com/v3/users/076837351e80251c1f0fc003afe43c7e"
      },
      "name": "IAMUserB",
      "password_expires_at": null,
      "pwd_status": true
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
