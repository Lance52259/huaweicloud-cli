# DescribeUser

This API is used to query details about an IAM Identity Center user based on the user ID. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `GET /v1/identity-stores/{{identity_store_id}}/users/{{user_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
hcloud IdentityCenterStore DescribeUser --cli-profile=profileName --identity_store_id=value --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "addresses": null,
  "created_at": 1687184129925,
  "created_by": "5146d03d8aaaaaaaaaaaabbae60620a5",
  "display_name": "Display name of a user.",
  "email_verified": true,
  "emails": [
    {
      "primary": true,
      "type": "Work",
      "value": "email@example.com"
    }
  ],
  "enabled": true,
  "external_ids": null,
  "identity_store_id": "d-a00aaaa33f",
  "locale": null,
  "name": {
    "family_name": "Family name.",
    "formatted": null,
    "given_name": "Given name.",
    "honorific_prefix": null,
    "honorific_suffix": null,
    "middle_name": null
  },
  "nickname": null,
  "phone_numbers": null,
  "preferred_language": null,
  "profile_url": null,
  "timezone": null,
  "title": null,
  "updated_at": 1687184129926,
  "updated_by": "5146d03d8aaaaaaaaaaaabbae60620a5",
  "user_id": "ac6aa714-daa7-1aaa-aaa2-6715aaaa4dd9",
  "user_name": "Username **u1**.",
  "user_type": null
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
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
