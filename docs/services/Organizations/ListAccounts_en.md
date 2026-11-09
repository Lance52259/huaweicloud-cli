# ListAccounts

This API is used to list all the accounts in an organization. It can be called only from the organization's management account or from a member account that is a delegated administrator for a cloud service. If a parent OU is specified, this API will return a list of all the accounts contained in the specified parent OU.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `GET /v1/organizations/accounts`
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
  --parent_id
    optional    string    query    Unique ID of the parent node (root OU or another OU).
  --with_register_contact_info
    optional    boolean    query    Indicates whether to return the account email address and mobile number. If this parameter is set to True, the maximum limit is 200.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Organizations ListAccounts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Organizations ListAccounts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Organizations ListAccounts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  accounts.[N].id
    string    Unique ID of an account.
  accounts.[N].urn
    string    Uniform resource name of the account.
  accounts.[N].join_method
    string    How an account joined an organization.
  accounts.[N].status
    string    Account status. It can be ACTIVE, SUSPENDED, or PENDING_CLOSURE.
  accounts.[N].joined_at
    string    Date when an account joined an organization.
  accounts.[N].name
    string    Account name.
  accounts.[N].mobile_phone
    string    Phone number.
  accounts.[N].intl_number_prefix
    string    Phone number prefix.
  accounts.[N].email
    string    Email address.
  accounts.[N].description
    string    Description message.
  page_info.next_marker
    string    Marker for the next set of results. If present, more output is available than is included in the current response. Use this value in the marker request parameter in a subsequent call to the operation to get the next part of the output. You should repeat this until the next_marker response element comes back as null.
  page_info.current_count
    integer    Number of items returned on the current page.
```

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
