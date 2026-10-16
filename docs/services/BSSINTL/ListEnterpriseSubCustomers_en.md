# ListEnterpriseSubCustomers

This API can be used by an enterprise master account to query member accounts on the self-built platform.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `GET /v2/enterprises/multi-accounts/sub-customers`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud BSSINTL ListEnterpriseSubCustomers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ListEnterpriseSubCustomers --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud BSSINTL ListEnterpriseSubCustomers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
