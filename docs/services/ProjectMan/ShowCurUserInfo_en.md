# ShowCurUserInfo

Obtains the current user information.

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/user`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud ProjectMan ShowCurUserInfo --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  domain_id
    string    Tenant ID
  domain_name
    string    Tenant Name
  user_num_id
    integer    User ID
  user_id
    string    Specifies the user ID.
  user_name
    string    User Name
  nick_name
    string    Nickname of the user.
  created_time
    integer    Created
  updated_time
    integer    Update time.
  gender
    string    Gender
  user_type
    string    User type,
    User: cloud user,
    Federation Account,
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_time": "1562318865000",
  "domain_id": "4e919d73499648e3b0292cd3cbef806a",
  "domain_name": "devcloud_devcloud_test_01",
  "gender": "male",
  "nick_name": "My name needs to be very, very long to detect the problem.",
  "updated_time": "1598074854000",
  "user_id": "a360371833bf4c558f796fd707b44daf",
  "user_name": "devcloud_devcloud_test_01",
  "user_num_id": "4060",
  "user_type": "User"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "PM.00000001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
