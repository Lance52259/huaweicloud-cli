# KeystoneShowUser

This API can be used by the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to query the details about a specified IAM user or used by an IAM user to query their own details.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3/users/{{user_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --user_id
    required    string    path    IAM user ID. For details about how to obtain a user ID, see [Obtaining a User ID](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
```

## Examples

```bash
hcloud IAM KeystoneShowUser/v3 --cli-profile=profileName --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  user.pwd_status
    boolean    Password status. true means that the password needs to be changed, and false means that the password does not need to be changed.
  user.domain_id
    string    ID of the account to which the IAM user belongs.
  user.last_project_id
    string    ID of the project that the IAM user lastly accessed before exiting the system.
  user.name
    string    IAM user name.
  user.description
    string    Description of the IAM user.
  user.password_expires_at
    string    UTC time when the password will expire. null indicates that the password has unlimited validity.
  user.links.self
    string    Resource link.
  user.links.previous
    string    Previous resource link.
  user.links.next
    string    Next resource link.
  user.id
    string    IAM user ID.
  user.enabled
    boolean    Enabling status of the IAM user. true (default value) indicates that the user is enabled. false indicates that the user is disabled.
  user.access_mode
    string    Access type of the IAM user.
     - default: programmatic access and management console access. This option is the default access type.
     - programmatic: programmatic access.
     - console: management console access.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "user": {
    "description": "--",
    "domain_id": "d78cbac186b744899480f25bd022f468",
    "enabled": true,
    "id": "7116d09f88fa41908676fdd4b039e95b",
    "last_project_id": "065a7c66da0010992ff7c0031e5a5e7d",
    "links": {
      "next": null,
      "previous": null,
      "self": "https://iam.huaweicloud.com/v3/users/07609fb9358010e21f7bc003751c7c32"
    },
    "name": "IAMUser",
    "password_expires_at": null,
    "pwd_status": true
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
