# ListVendorAccount

Query account information for all cloud providers (such as Alibaba Cloud, AWS, Azure, and HCS)

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/vendor-account`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    required    integer    query    The number of entries displayed per page in pagination query
  --account_id
    optional    string    query    Account ID of the vendor
  --account_name
    optional    string    query    Account Name
  --marker
    optional    string    query    Pagination parameters, last ID of the previous page request
  --offset
    optional    string    query    Pagination query offset, indicating the query starts from this offset
  --vendor
    optional    string    query    Supplier
```

## Examples

1. Run `hcloud COC ListVendorAccount --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListVendorAccount --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "account_id": "value",
    "account_name": "value",
    "limit": 1,
    "marker": "value",
    "offset": "value",
    "vendor": "value"
  }
}
```

```bash
hcloud COC ListVendorAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].id
    string    Cloud vendor account ID assigned by CMDB
  data.[N].vendor
    string    yunguang Commercial Information
  data.[N].account_id
    string    Account ID of the vendor
  data.[N].domain_id
    string    domain id
  data.[N].account_name
    string    account name
  data.[N].ak
    string    account ak
  data.[N].sync_status
    string    task status
  data.[N].failure_msg
    string    failure message
  data.[N].sync_date
    string    synchronized time
  data.[N].create_time
    string    create time
  data.[N].update_time
    string    update time
  total
    integer    total number of resources
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "account_id": "ssstest21321",
      "account_name": "ssssss",
      "ak": "sss",
      "create_time": "7/31/25, 5:07 PM",
      "domain_id": "dc2d76541f754d68a4c8d150262d92c2",
      "failure_msg": null,
      "id": "688b32521c083f512c338cf2",
      "sync_date": null,
      "sync_status": null,
      "update_time": "7/31/25, 5:07 PM",
      "vendor": "HCS"
    },
    {
      "account_id": "52.154.20.10",
      "account_name": "dhsdhsdhsd",
      "ak": "test_api_1",
      "create_time": "7/24/25, 3:46 PM",
      "domain_id": "dc2d76541f754d68a4c8d150262d92c2",
      "failure_msg": "network is disconnected or the user or password is incorrect.",
      "id": "6881e4d870bbfa13eb9fb988",
      "sync_date": "7/31/25, 4:44 PM",
      "sync_status": "failed",
      "update_time": "7/24/25, 3:46 PM",
      "vendor": "HCS"
    }
  ],
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
