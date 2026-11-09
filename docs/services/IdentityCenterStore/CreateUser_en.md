# CreateUser

This API is used to create an IAM Identity Center user in a specified IdentityStore. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `POST /v1/identity-stores/{{identity_store_id}}/users`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --identity_store_id
    required    string    path    Globally unique ID of an identity source.
  --display_name
    required    string    body    Display name of a user.
  --emails.[N].primary
    required    boolean    body    Boolean value, indicating whether this is a user's primary email address.
  --emails.[N].type
    required    string    body    Email address type.
  --emails.[N].value
    required    string    body    Email address.
  --name
    required    string    body    User's name.
  --name.family_name
    required    string    body    Family name of a user.
  --name.given_name
    required    string    body    Given name of a user.
  --password_mode
    required    string    body    Initialize the password method, one-time password/email
  --user_name
    required    string    body    Username, which uniquely identifies a user.
  --addresses.[N].country
    optional    string    body    Country or region.
  --addresses.[N].formatted
    optional    string    body    Formatted address information.
  --addresses.[N].locality
    optional    string    body    Location.
  --addresses.[N].postal_code
    optional    string    body    Postal code.
  --addresses.[N].primary
    optional    boolean    body    Boolean value, indicating whether this is a user's primary address.
  --addresses.[N].region
    optional    string    body    Region.
  --addresses.[N].street_address
    optional    string    body    Street.
  --addresses.[N].type
    optional    string    body    Address type.
  --emails.[N].verification_status
    optional    string    body    Verification status of an email address.
  --enterprise
    optional    string    body    User work information.
  --enterprise.cost_center
    optional    string    body    Cost Center.
  --enterprise.department
    optional    string    body    Department.
  --enterprise.division
    optional    string    body    Division.
  --enterprise.employee_number
    optional    string    body    Employee ID.
  --enterprise.manager
    optional    string    body    Manager.
  --enterprise.manager.value
    optional    string    body    Manager information.
  --enterprise.organization
    optional    string    body    Organization.
  --locale
    optional    string    body    Geographical area or location of a user.
  --name.formatted
    optional    string    body    Formatted name to be displayed.
  --name.honorific_prefix
    optional    string    body    Prefix of a user's name.
  --name.honorific_suffix
    optional    string    body    Suffix of a user's name.
  --name.middle_name
    optional    string    body    Middle name of a user.
  --nickname
    optional    string    body    User alias.
  --phone_numbers.[N].primary
    optional    boolean    body    Boolean value, indicating whether this is a user's primary phone number.
  --phone_numbers.[N].type
    optional    string    body    Phone number type.
  --phone_numbers.[N].value
    optional    string    body    Phone number.
  --preferred_language
    optional    string    body    User's preferred language.
  --profile_url
    optional    string    body    URL associated with a user.
  --timezone
    optional    string    body    User time zone.
  --title
    optional    string    body    User title.
  --user_type
    optional    string    body    User type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IdentityCenterStore CreateUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenterStore CreateUser --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "addresses": [
      {
        "country": "string",
        "formatted": "string",
        "locality": "string",
        "postal_code": "string",
        "primary": true,
        "region": "string",
        "street_address": "string",
        "type": "string"
      }
    ],
    "display_name": "string",
    "emails": [
      {
        "primary": true,
        "type": "string",
        "value": "string",
        "verification_status": "NOT_VERIFIED"
      }
    ],
    "enterprise": {
      "cost_center": "string",
      "department": "string",
      "division": "string",
      "employee_number": "string",
      "manager": {
        "value": "string"
      },
      "organization": "string"
    },
    "locale": "string",
    "name": {
      "family_name": "string",
      "formatted": "string",
      "given_name": "string",
      "honorific_prefix": "string",
      "honorific_suffix": "string",
      "middle_name": "string"
    },
    "nickname": "string",
    "password_mode": "EMAIL",
    "phone_numbers": [
      {
        "primary": true,
        "type": "string",
        "value": "string"
      }
    ],
    "preferred_language": "string",
    "profile_url": "string",
    "timezone": "string",
    "title": "string",
    "user_name": "string",
    "user_type": "string"
  },
  "path": {
    "identity_store_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IdentityCenterStore CreateUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  identity_store_id
    string    Globally unique ID of an identity source.
  user_id
    string    Globally unique ID of an IAM Identity Center user in the identity source.
  password
    string    One-time password used for password initialization.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "identity_store_id": "d-a00aaaa33f",
  "password": "one-time-password-123",
  "user_id": "ac6aa714-daa7-1aaa-aaa2-6715aaaa4dd9"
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
### Error response example (HTTP 409)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
