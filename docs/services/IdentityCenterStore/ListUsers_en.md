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
