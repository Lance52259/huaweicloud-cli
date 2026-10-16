# ListIndirectPartners

A Huawei Cloud distributor can query its associated Huawei Cloud resellers.

For details, visit  [here](https://support.huaweicloud.com/en-us/usermanual-bpconsole/dp_120210.html).

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v2/partners/indirect-partners/query`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --account_name
    optional    string    body    Account name of a reseller.If this parameter is not included in the request parameters, is set to "", or is set to null, it cannot be used as a filter criterion.
  --associated_on_begin
    optional    string    body    Start time of the association between a reseller and a distributor.The time is in the UTC format (time zone is required), for example, 2016-03-28T00:00:00Z.If this parameter is not included in the request parameters or is set to null, it cannot be used as a filter criterion.
  --associated_on_end
    optional    string    body    End time of the association between a reseller and a distributor.The time is in the UTC format (time zone is required), for example, 2016-03-28T00:00:00Z.If this parameter is not included in the request parameters or is set to null, it cannot be used as a filter criterion.
  --indirect_partner_id
    optional    string    body    Reseller ID.This parameter is mandatory if you want to query a specific reseller.
  --limit
    optional    integer    body    Maximum number of records in each query. The default value is 10.
  --offset
    optional    integer    body    Offset, starting from 0. The default value is 0.
```

## Examples

1. Run `hcloud BSSINTL ListIndirectPartners --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ListIndirectPartners --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "account_name": "value",
    "associated_on_begin": "value",
    "associated_on_end": "value",
    "indirect_partner_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud BSSINTL ListIndirectPartners --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Number of records that meet the search conditions. This parameter is returned only when the operation is successful.
  indirect_partners.[N].indirect_partner_id
    string    Reseller ID.
  indirect_partners.[N].mobile_phone
    string    Mobile number of a reseller.
  indirect_partners.[N].email
    string    Email address of a reseller.
  indirect_partners.[N].account_name
    string    Account name of a reseller.
  indirect_partners.[N].name
    string    Reseller name.
  indirect_partners.[N].associated_on
    string    Time when a reseller is associated with a Huawei Cloud distributor.The time is in the UTC format (time zone is required), for example, 2016-03-28T00:00:00Z.
  indirect_partners.[N].account_manager_id
    string    Account name of an account manager for login
  indirect_partners.[N].account_manager_name
    string    Account manager name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "indirect_partners": [
    {
      "account_manager_id": "manager_id",
      "account_manager_name": "manager_name",
      "account_name": "account_name",
      "associated_on": "2017-12-17T10:32:02Z",
      "email": "xxx@huawei.com",
      "indirect_partner_id": "c9e731c4663646988ef4cdb3122837b6",
      "mobile_phone": "186xxxxxxxxx",
      "name": "account_name2"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
