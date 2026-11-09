# ListAccountAgencies

This API is used to list all agencies or trust agencies assigned to a user by an account.

- Service: IdentityCenterPortalAPI (IdentityCenterPortalAPI)
- API Version: v1
- Request: `GET /v1/assigned-agencies`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IdentityCenterPortalAPI ListAccountAgencies --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenterPortalAPI ListAccountAgencies --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "account_id": "value",
    "limit": 1,
    "marker": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IdentityCenterPortalAPI ListAccountAgencies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  agency_list.[N].account_id
    string    Globally unique account ID assigned to a user.
  agency_list.[N].agency_name
    string    Name of the agency or trust agency assigned to a user.
  agency_list.[N].permission_set_name
    string    Name of a permission set.
  agency_list.[N].agency_urn
    string    Uniform Resource Name (URN) of an agency or trust agency.
  agency_list.[N].description
    string    Description.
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
