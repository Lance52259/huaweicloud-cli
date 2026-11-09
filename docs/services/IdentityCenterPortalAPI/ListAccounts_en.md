# ListAccounts

This API is used to list all accounts assigned to a user.

- Service: IdentityCenterPortalAPI (IdentityCenterPortalAPI)
- API Version: v1
- Request: `GET /v1/assigned-accounts`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --access-token
    required    string    header    Access token issued through the token creation API.
  --limit
    optional    integer    query    Maximum number of results on a page.
  --marker
    optional    string    query    Pagination marker, which is used only for paging APIs.
```

## Examples

```bash
hcloud IdentityCenterPortalAPI ListAccounts --cli-profile=profileName --access-token=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  account_list.[N].account_id
    string    Globally unique account ID assigned to a user.
  account_list.[N].account_name
    string    Name of the account assigned to a user.
  account_list.[N].email_address
    string    Email address of the account assigned to a user.
  page_info
    string    Pagination information.
  page_info.next_marker
    string    If present, more output is available than that included in the current response. To get the next part of the output, use this value in the request parameter in a subsequent call to the same API. You should repeat calling until the **next_marker** parameter is null in a response.
  page_info.current_count
    integer    Number of records returned on this page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "account_list": [
    {
      "account_id": "5146d03d8aaaaaaaaaaaabbae60620a5",
      "account_name": "example-account-name",
      "email_address": "email@example.com"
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
