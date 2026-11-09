# ListUsers

This API is used to list IAM Identity Center users in a specified IdentityStore. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `GET /v1/identity-stores/{{identity_store_id}}/users`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --identity_store_id
    required    string    path    Globally unique ID of an identity source.
  --limit
    optional    integer    query    Maximum number of results returned for each request.
  --marker
    optional    string    query    Pagination marker.
  --user_name
    optional    string    query    Username.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IdentityCenterStore ListUsers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenterStore ListUsers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "identity_store_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "user_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IdentityCenterStore ListUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  page_info
    string    Pagination information.
  page_info.next_marker
    string    If present, more output is available than that included in the current response. To get the next part of the output, use this value in the request parameter in a subsequent call to the same API. You should repeat calling until the **next_marker** parameter is null in a response.
  page_info.current_count
    integer    Number of items returned on this page.
  users.[N].addresses.[N].country
    string    Country or region.
  users.[N].addresses.[N].formatted
    string    Formatted address information.
  users.[N].addresses.[N].locality
    string    Location.
  users.[N].addresses.[N].postal_code
    string    Postal code.
  users.[N].addresses.[N].primary
    boolean    Boolean value, indicating whether this is a user's primary address.
  users.[N].addresses.[N].region
    string    Region.
  users.[N].addresses.[N].street_address
    string    Street.
  users.[N].addresses.[N].type
    string    Address type.
  users.[N].display_name
    string    Display name of a user.
  users.[N].emails.[N].primary
    boolean    Boolean value, indicating whether this is a user's primary email address.
  users.[N].emails.[N].type
    string    Email address type.
  users.[N].emails.[N].value
    string    Email address.
  users.[N].emails.[N].verification_status
    string    Verification status of an email address.
  users.[N].external_id
    string    Identifier assigned by an external identity source to a resource.
  users.[N].external_ids.[N].id
    string    Resource ID issued by an external identity provider.
  users.[N].external_ids.[N].issuer
    string    Issuer of an external ID.
  users.[N].identity_store_id
    string    Globally unique ID of an identity source.
  users.[N].locale
    string    Geographical area or location of a user.
  users.[N].name
    string    User's name.
  users.[N].name.family_name
    string    Family name of a user.
  users.[N].name.formatted
    string    Formatted name to be displayed.
  users.[N].name.given_name
    string    Given name of a user.
  users.[N].name.honorific_prefix
    string    Prefix of a user's name.
  users.[N].name.honorific_suffix
    string    Suffix of a user's name.
  users.[N].name.middle_name
    string    Middle name of a user.
  users.[N].nickname
    string    User alias.
  users.[N].phone_numbers.[N].primary
    boolean    Boolean value, indicating whether this is a user's primary phone number.
  users.[N].phone_numbers.[N].type
    string    Phone number type.
  users.[N].phone_numbers.[N].value
    string    Phone number.
  users.[N].preferred_language
    string    User's preferred language.
  users.[N].profile_url
    string    URL associated with a user.
  users.[N].timezone
    string    User time zone.
  users.[N].title
    string    User title.
  users.[N].user_id
    string    Globally unique ID of an IAM Identity Center user in the identity source.
  users.[N].user_name
    string    Username, which uniquely identifies a user.
  users.[N].user_type
    string    User type.
  users.[N].created_at
    integer    Timestamp when a user is created.
  users.[N].created_by
    string    Creator.
  users.[N].updated_at
    integer    Timestamp when a user is updated.
  users.[N].updated_by
    string    Updater.
  users.[N].enabled
    boolean    Boolean value, indicating whether a user is enabled.
  users.[N].enterprise
    string    User work information.
  users.[N].enterprise.cost_center
    string    Cost Center.
  users.[N].enterprise.department
    string    Department.
  users.[N].enterprise.division
    string    Division.
  users.[N].enterprise.employee_number
    string    Employee ID.
  users.[N].enterprise.manager
    string    Manager.
  users.[N].enterprise.manager.value
    string    Manager information.
  users.[N].enterprise.organization
    string    Organization.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": null
  },
  "users": [
    {
      "addresses": null,
      "created_at": 1687184129925,
      "created_by": "5146d03d8aaaaaaaaaaaabbae60620a5",
      "display_name": "Display name of a user.",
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
