# ListSessions

This API is used to query the login session information of a specified user. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `GET /v1/identity-stores/{{identity_store_id}}/users/{{user_id}}/sessions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --identity_store_id
    required    string    path    Globally unique ID of an identity source.
  --user_id
    required    string    path    Globally unique ID of an IAM Identity Center user in the identity source.
```

## Examples

```bash
hcloud IdentityCenterStore ListSessions --cli-profile=profileName --identity_store_id=value --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  session_list.[N].creation_time
    integer    Session creation time.
  session_list.[N].ip_address
    string    IP address of a user.
  session_list.[N].session_id
    string    Session ID.
  session_list.[N].session_not_valid_after
    integer    Session expiration time.
  session_list.[N].user_agent
    string    User client information.
  session_list.[N].user_id
    string    Unique user ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "session_list": [
    {
      "creation_time": 1753858567,
      "ip_address": "your ip",
      "session_id": "ea70c04b-d510-41c7-b0d1-51d56xxxx",
      "session_not_valid_after": 1753887367,
      "user_agent": "[Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/138.0.0.0 Safari/537.36]",
      "user_id": "201dca3f-965b-4311-xxxx-xxxx"
    }
  ]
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
