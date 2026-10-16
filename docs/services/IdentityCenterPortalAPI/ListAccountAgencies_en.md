# ListAccountAgencies

This API is used to list all agencies or trust agencies assigned to a user by an account.

- Service: IdentityCenterPortalAPI (IdentityCenterPortalAPI)
- API Version: v1
- Request: `GET /v1/assigned-agencies`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --access-token
    required    string    header    Access token issued through the token creation API.
  --account_id
    required    string    query    Globally unique ID of an account.
  --limit
    optional    integer    query    Maximum number of results on a page.
  --marker
    optional    string    query    Pagination marker, which is used only for paging APIs.
```

## Examples

1. Run `hcloud IdentityCenterPortalAPI ListAccountAgencies --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenterPortalAPI ListAccountAgencies --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "account_id": "value",
    "limit": 1,
    "marker": "value"
  }
}
```

```bash
hcloud IdentityCenterPortalAPI ListAccountAgencies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agency_list": [
    {
      "account_id": "5146d03d8aaaaaaaaaaaabbae60620a5",
      "agency_name": "example-agency-name",
      "agency_urn": "example-agency-urn",
      "description": "example agency",
      "permission_set_name": "example-permission-set-name"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": null
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
