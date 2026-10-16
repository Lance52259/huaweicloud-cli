# ListUsers

This API is provided for the administrator to list all users.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3.0/OS-USER/users`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud IAM ListUsers/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  users.[N].areacode
    string    Country code.
  users.[N].create_time
    string    Time when the IAM user was created.
  users.[N].description
    string    Description of the IAM user.
  users.[N].domain_id
    string    ID of the account to which the IAM user belongs.
  users.[N].email
    string    Email address.
  users.[N].enabled
    boolean    Enabling status of the IAM user. true (default value) indicates that the user is enabled. false indicates that the user is disabled.
  users.[N].id
    string    IAM user ID.
  users.[N].last_login_time
    string    Last login time of the IAM user.
  users.[N].links.next
    string    Next resource link.
  users.[N].links.previous
    string    Previous resource link.
  users.[N].links.self
    string    Resource link.
  users.[N].name
    string    IAM user name.
  users.[N].phone
    string    Mobile number.
  users.[N].pwd_status
    string    Password status. true means that the password needs to be changed, and false means that the password does not need to be changed.
  users.[N].pwd_strength
    string    Password strength. The value can be low, middle, high, or none.
  users.[N].update_time
    string    Time when the IAM user was last updated.
  users.[N].xuser_id
    string    ID of the IAM user in the external system.
  users.[N].xuser_type
    string    Type of the IAM user in the external system.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "users": [
    {
      "areacode": "",
      "create_time": "2020-08-13 07:45:41.0",
      "description": "",
      "domain_id": "099cbd67ba0033f40f0cc01b826ccae0",
      "email": "",
      "enabled": true,
      "id": "099cbd7e438033f51f03c01b212cf88f",
      "last_login_time": "2020-09-15 19:36:48.0",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.myhuaweicloud.com/v3.0/OS-USER/users/099cbd7e438033f51f03c01b212cf99f"
      },
      "name": "happy003",
      "phone": "-",
      "pwd_status": false,
      "pwd_strength": "high",
      "update_time": null,
      "xuser_id": "",
      "xuser_type": ""
    },
    {
      "areacode": "",
      "create_time": "2020-08-13 07:45:41.0",
      "description": "aaa",
      "domain_id": "099cbd67ba0033f40f0cc01b826ccae0",
      "email": "",
      "enabled": true,
      "id": "099cbd7e438033f51f03c01b212cf99f",
      "last_login_time": "2020-09-15 19:36:48.0",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.myhuaweicloud.com/v3.0/OS-USER/users/099cbd7e438033f51f03c01b212cf99f"
      },
      "name": "happy009",
      "phone": "-",
      "pwd_status": false,
      "pwd_strength": "high",
      "update_time": null,
      "xuser_id": "",
      "xuser_type": ""
    }
  ]
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "IAM.0001",
  "error_msg": "The request you have made requires authentication."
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
