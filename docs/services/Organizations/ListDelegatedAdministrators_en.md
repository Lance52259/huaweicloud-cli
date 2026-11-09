# ListDelegatedAdministrators

This API is used to list the accounts that are designated as delegated administrators in an organization. It can be called only from the organization's management account or from a member account that is a delegated administrator for a cloud service.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `GET /v1/organizations/delegated-administrators`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    Maximum number of results on a page.
  --marker
    optional    string    query    Pagination marker.
  --service_principal
    optional    string    query    Name of the service principal.
```

## Examples

```bash
hcloud Organizations ListDelegatedAdministrators --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  delegated_administrators.[N].delegation_enabled_at
    string    Date when the account was designated as a delegated administrator.
  delegated_administrators.[N].account_id
    string    Unique ID of an account.
  delegated_administrators.[N].account_urn
    string    Uniform resource name of the account.
  delegated_administrators.[N].join_method
    string    How an account joined an organization.
  delegated_administrators.[N].joined_at
    string    Date when an account became a part of an organization.
  delegated_administrators.[N].account_name
    string    Account name.
  page_info.next_marker
    string    Marker for the next set of results. If present, more output is available than is included in the current response. Use this value in the marker request parameter in a subsequent call to the operation to get the next part of the output. You should repeat this until the next_marker response element comes back as null.
  page_info.current_count
    integer    Number of items returned on the current page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "delegated_administrators": [
    {
      "account_id": "0a6d25d23900d45c0faac010e0fb4de0",
      "account_name": "paas_iam_573331",
      "account_urn": "urnstring",
      "delegation_enabled_at": "autoservice0922102321263V58H",
      "join_method": "invited",
      "joined_at": "2022-08-24T06:41:15Z"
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
