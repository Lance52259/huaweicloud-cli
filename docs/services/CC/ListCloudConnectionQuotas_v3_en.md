# ListCloudConnectionQuotas

This API is used to query cloud connection resource quotas.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/ccaas/quotas`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC ListCloudConnectionQuotas/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListCloudConnectionQuotas/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  },
  "query": {
    "cloud_connection_id": "value",
    "limit": 10,
    "marker": "f4bb2b35-438d-42a1-a281-76f30794a0b0",
    "quota_type": "value",
    "region_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC ListCloudConnectionQuotas/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
  quotas.[N]
    array<string>    Quotas.
```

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
