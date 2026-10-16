# ListGroups

This API is used to list IAM Identity Center user groups in a specified IdentityStore. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `GET /v1/identity-stores/{{identity_store_id}}/groups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud IdentityCenterStore ListGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenterStore ListGroups --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud IdentityCenterStore ListGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
