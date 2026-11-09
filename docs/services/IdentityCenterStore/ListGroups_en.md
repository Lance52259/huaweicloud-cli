# ListGroups

This API is used to list IAM Identity Center user groups in a specified IdentityStore. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `GET /v1/identity-stores/{{identity_store_id}}/groups`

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
    optional    string    query    This API is used to query user group information by display name using fuzzy matching.
  --limit
    optional    integer    query    Maximum number of results returned for each request.
  --marker
    optional    string    query    Pagination marker.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IdentityCenterStore ListGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenterStore ListGroups --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "identity_store_id": "value"
  },
  "query": {
    "display_name": "value",
    "limit": 1,
    "marker": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IdentityCenterStore ListGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  groups.[N].description
    string    Group description.
  groups.[N].display_name
    string    Display name of a group.
  groups.[N].external_id
    string    Identifier assigned by an external identity source to a resource.
  groups.[N].external_ids.[N].id
    string    Resource ID issued by an external identity provider.
  groups.[N].external_ids.[N].issuer
    string    Issuer of an external ID.
  groups.[N].group_id
    string    Globally unique ID of an IAM Identity Center group in the identity source.
  groups.[N].identity_store_id
    string    Globally unique ID of an identity source.
  groups.[N].created_at
    integer    Creation timestamp.
  groups.[N].created_by
    string    Creator.
  groups.[N].updated_at
    integer    Update timestamp.
  groups.[N].updated_by
    string    Updater.
  page_info
    string    Pagination information.
  page_info.next_marker
    string    If present, more output is available than that included in the current response. To get the next part of the output, use this value in the request parameter in a subsequent call to the same API. You should repeat calling until the **next_marker** parameter is null in a response.
  page_info.current_count
    integer    Number of items returned on this page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "groups": [
    {
      "created_at": 1677175760379,
      "created_by": "5146d03d8aaaaaaaaaaaabbae60620a5",
      "description": "Example user group.",
      "display_name": "User group **g1**.",
      "external_ids": null,
      "group_id": "0efaa0db-6aa4-7aaa-6aa5-c222aaaaf31a",
      "identity_store_id": "d-a00aaaa33f",
      "updated_at": 1677175760379,
      "updated_by": "5146d03d8aaaaaaaaaaaabbae60620a5"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": null
  }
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
