# ListEnterpriseSubCustomers

This API can be used by an enterprise master account to query member accounts on the self-built platform.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `GET /v2/enterprises/multi-accounts/sub-customers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --fuzzy_query
    optional    integer    query    Whether to perform a fuzzy search for the display name and account name of the enterprise member account. The default value is 0 (indicating not to perform a fuzzy search).
  --limit
    optional    integer    query    Number of records queried each time. The default value is 10.
  --offset
    optional    integer    query    Offset, starting from 0. The default value is 0.
  --org_id
    optional    string    query    ID of the organization to which the member account belongs.
  --sub_customer_account_name
    optional    string    query    Account name of the enterprise member account.The value of fuzzy_query determines whether to perform a fuzzy search. Only prefix, suffix, or middle part can be used for fuzzy search. The content you enter for fuzzy search cannot contain spaces.
  --sub_customer_display_name
    optional    string    query    Display name of the enterprise member account.The value of fuzzy_query determines whether to perform a fuzzy search. Only prefix, suffix, or middle part can be used for fuzzy search. The content you enter for fuzzy search cannot contain spaces.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL ListEnterpriseSubCustomers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ListEnterpriseSubCustomers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "fuzzy_query": 1,
    "limit": 1,
    "offset": 1,
    "org_id": "value",
    "sub_customer_account_name": "value",
    "sub_customer_display_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL ListEnterpriseSubCustomers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Number of customers returned in the response, which is available only when the API calling is successful.
  sub_customer_infos.[N].id
    string    Customer ID of the enterprise member account.
  sub_customer_infos.[N].name
    string    Account name of the enterprise member account.
  sub_customer_infos.[N].display_name
    string    Display name of the enterprise member account.Special characters are allowed.
  sub_customer_infos.[N].status
    integer    Member account statuses. The values are as follows:1: Normal2: Creating3: Closing4: Closed101: Registering102: To be activated
  sub_customer_infos.[N].org_id
    string    ID of the organization to which the member account belongs.
  sub_customer_infos.[N].org_name
    string    Name of the organization to which the member account belongs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sub_customer_infos": [
    {
      "display_name": "A8****F112",
      "id": "4C2DC9********2F8F890E654589C2F7",
      "name": "A8****F112",
      "org_id": "65419",
      "org_name": "Level-1 organization",
      "status": 1
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
