# ListCloudConnectionQuotas

This API is used to query cloud connection resource quotas.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/ccaas/quotas`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --cloud_connection_id
    optional    string    query    Cloud connection ID. This parameter is mandatory when you query the value of each of the three parameters: **cloud_connection_region**, **cloud_connection_route**, and **region_network_instance**.
  --limit
    optional    integer    query    Number of records returned on each page.
    The value ranges from 1 to 2000.
  --marker
    optional    string    query    Pagination query information. You can obtain the **marker** values from the response of the last API call. You can enter the **marker** value of the previous page or the next page. If you enter the **marker** value of the previous page, the previous page will be queried. If you enter the **marker** value of the next page, the next page will be queried. During pagination query, the query criteria, including the filters, sorting criteria, and the **limit** value, cannot be modified.
  --quota_type
    optional    string    query    Quota type.
    
    - **cloud_connection**: the maximum number of cloud connections that can be created in an account
    - **cloud_connection_region**: the maximum number of regions where a cloud connection can be used
    - **cloud_connection_route**: the maximum number of routes that can be added to a cloud connection
    - **region_network_instance**: the maximum number of network instances that can be loaded to a cloud connection in a region
  --region_id
    optional    string    query    Region ID. This parameter is mandatory when you query the value of **region_network_instance**.
```

## Examples

1. Run `hcloud CC ListCloudConnectionQuotas/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListCloudConnectionQuotas/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "cloud_connection_id": "value",
    "limit": 1,
    "marker": "value",
    "quota_type": "value",
    "region_id": "value"
  }
}
```

```bash
hcloud CC ListCloudConnectionQuotas/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": [
    {
      "domain_id": "XXX",
      "quota_number": 6,
      "quota_type": "cloud_connection",
      "quota_used": 3
    }
  ],
  "request_id": "XXX"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
