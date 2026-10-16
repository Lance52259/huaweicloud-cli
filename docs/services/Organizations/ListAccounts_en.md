# ListAccounts

This API is used to list all the accounts in an organization. It can be called only from the organization's management account or from a member account that is a delegated administrator for a cloud service. If a parent OU is specified, this API will return a list of all the accounts contained in the specified parent OU.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `GET /v1/organizations/accounts`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    integer    query    Maximum number of results on a page.
  --marker
    optional    string    query    Pagination marker.
  --parent_id
    optional    string    query    Unique ID of the parent node (root OU or another OU).
  --with_register_contact_info
    optional    boolean    query    Indicates whether to return the account email address and mobile number. If this parameter is set to True, the maximum limit is 200.
```

## Examples

1. Run `hcloud Organizations ListAccounts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Organizations ListAccounts --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "limit": 1,
    "marker": "value",
    "parent_id": "value",
    "with_register_contact_info": true
  }
}
```

```bash
hcloud Organizations ListAccounts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "accounts": [
    {
      "id": "05261f923e80d3890f33c0056e9b3f80",
      "join_method": "invited",
      "joined_at": "2022-08-24T06:41:15Z",
      "name": "paas_iam_573331",
      "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:account:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/05261f923e80d3890f33c0056e9b3f80"
    }
  ],
  "page_info": {
    "current_count": 100,
    "next_marker": "ou-taowxgy4xbme6m4x3c2iijbxw7yj8fcw"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
