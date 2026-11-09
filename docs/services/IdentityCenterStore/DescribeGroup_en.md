# DescribeGroup

This API is used to query details about an IAM Identity Center user group based on the group ID. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `GET /v1/identity-stores/{{identity_store_id}}/groups/{{group_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --group_id
    required    string    path    Globally unique ID of an IAM Identity Center group in the identity source.
  --identity_store_id
    required    string    path    Globally unique ID of an identity source.
```

## Examples

```bash
hcloud IdentityCenterStore DescribeGroup --cli-profile=profileName --group_id=value --identity_store_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  description
    string    Group description.
  display_name
    string    Display name of a group.
  external_id
    string    Identifier assigned by an external identity source to a resource.
  external_ids.[N].id
    string    Resource ID issued by an external identity provider.
  external_ids.[N].issuer
    string    Issuer of an external ID.
  group_id
    string    Globally unique ID of an IAM Identity Center group in the identity source.
  identity_store_id
    string    Globally unique ID of an identity source.
  created_at
    integer    Creation timestamp.
  created_by
    string    Creator.
  updated_at
    integer    Update timestamp.
  updated_by
    string    Updater.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": 1677175760379,
  "created_by": "5146d03d8aaaaaaaaaaaabbae60620a5",
  "description": "Example user group.",
  "display_name": "User group name **g1**.",
  "external_ids": null,
  "group_id": "0efaa0db-6aa4-7aaa-6aa5-c222aaaaf31a",
  "identity_store_id": "d-a00aaaa33f",
  "updated_at": 1677175760379,
  "updated_by": "5146d03d8aaaaaaaaaaaabbae60620a5"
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
