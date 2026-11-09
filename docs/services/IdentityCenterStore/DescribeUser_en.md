# DescribeUser

This API is used to query details about an IAM Identity Center user based on the user ID. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `GET /v1/identity-stores/{{identity_store_id}}/users/{{user_id}}`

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
hcloud IdentityCenterStore DescribeUser --cli-profile=profileName --identity_store_id=value --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  addresses.[N].country
    string    Country or region.
  addresses.[N].formatted
    string    Formatted address information.
  addresses.[N].locality
    string    Location.
  addresses.[N].postal_code
    string    Postal code.
  addresses.[N].primary
    boolean    Boolean value, indicating whether this is a user's primary address.
  addresses.[N].region
    string    Region.
  addresses.[N].street_address
    string    Street.
  addresses.[N].type
    string    Address type.
  display_name
    string    Display name of a user.
  emails.[N].primary
    boolean    Boolean value, indicating whether this is a user's primary email address.
  emails.[N].type
    string    Email address type.
  emails.[N].value
    string    Email address.
  emails.[N].verification_status
    string    Verification status of an email address.
  external_id
    string    Identifier assigned by an external identity source to a resource.
  external_ids.[N].id
    string    Resource ID issued by an external identity provider.
  external_ids.[N].issuer
    string    Issuer of an external ID.
  identity_store_id
    string    Globally unique ID of an identity source.
  locale
    string    Geographical area or location of a user.
  name
    string    User's name.
  name.family_name
    string    Family name of a user.
  name.formatted
    string    Formatted name to be displayed.
  name.given_name
    string    Given name of a user.
  name.honorific_prefix
    string    Prefix of a user's name.
  name.honorific_suffix
    string    Suffix of a user's name.
  name.middle_name
    string    Middle name of a user.
  nickname
    string    User alias.
  phone_numbers.[N].primary
    boolean    Boolean value, indicating whether this is a user's primary phone number.
  phone_numbers.[N].type
    string    Phone number type.
  phone_numbers.[N].value
    string    Phone number.
  preferred_language
    string    User's preferred language.
  profile_url
    string    URL associated with a user.
  timezone
    string    User time zone.
  title
    string    User title.
  user_id
    string    Globally unique ID of an IAM Identity Center user in the identity source.
  user_name
    string    Username, which uniquely identifies a user.
  user_type
    string    User type.
  created_at
    integer    Timestamp when a user is created.
  created_by
    string    Creator.
  updated_at
    integer    Timestamp when a user is updated.
  updated_by
    string    Updater.
  email_verified
    boolean    Boolean value, indicating whether the email address of a user is verified.
  enabled
    boolean    Boolean value, indicating whether a user is enabled.
  enterprise
    string    User work information.
  enterprise.cost_center
    string    Cost Center.
  enterprise.department
    string    Department.
  enterprise.division
    string    Division.
  enterprise.employee_number
    string    Employee ID.
  enterprise.manager
    string    Manager.
  enterprise.manager.value
    string    Manager information.
  enterprise.organization
    string    Organization.
```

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
