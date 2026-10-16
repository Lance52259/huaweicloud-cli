# ShowUserDetail

This interface is used to query user details based on the user id.

- Service: CSMS (CSMS)
- API Version: v1
- Request: `GET /v1/csms/users/{{user_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --user_id
    required    string    path    User id.
```

## Examples

```bash
hcloud CSMS ShowUserDetail --cli-profile=profileName --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  user_id
    string    User id
  org_id
    string    Organization to which a user belongs
  user_name
    string    User name
  name
    string    Name
  mobile
    string    Mobile phone number
  email
    string    Mailbox
  pwd_must_modify
    boolean    Indicates whether to force password change upon first login.
  pwd_change_at
    string    Password change Time
  created_at
    string    Creation time
  updated_at
    string    Last modification time
  disabled
    boolean    Whether to disable
  grade
    integer    Trustworthiness level
  locked
    string    Locked or not
  extension
    object    Customizing extended attributes
  user_org_relation_list.[N].org_id
    string    Organization id
  user_org_relation_list.[N].relation_type
    string    Relation type
  domain_id
    string    Tenant id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2022-04-13 16:57:36.532",
  "disabled": false,
  "email": "zhangsan@example.com",
  "extension": {},
  "grade": 1,
  "locked": false,
  "mobile": "12345678901",
  "name": "zhangsan",
  "org_id": "20220117125622909-9346-35755733F",
  "pwd_change_at": "2022-04-14 10:14:01.988",
  "pwd_must_modify": true,
  "updated_at": "2022-04-14 10:14:01.979",
  "user_id": "20220413165737132-3BA0-91FCA2CB7",
  "user_name": "zhangsan",
  "user_org_relation_list": [
    {
      "org_id": "20220117125622909-9346-35755733F",
      "relation_type": 1
    },
    {
      "org_id": "20220415103506608-AF59-5CC9081B9",
      "relation_type": 0
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
