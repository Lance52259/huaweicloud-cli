# ListBandwidthPackageSites

This API is used to query the bandwidth site list.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/ccaas/bandwidth-packages/sites`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --limit
    optional    integer    query    Number of records returned on each page.
    The value ranges from 1 to 2000.
  --marker
    optional    string    query    Pagination query information. You can obtain the **marker** values from the response of the last API call. You can enter the **marker** value of the previous page or the next page. If you enter the **marker** value of the previous page, the previous page will be queried. If you enter the **marker** value of the next page, the next page will be queried. During pagination query, the query criteria, including the filters, sorting criteria, and the **limit** value, cannot be modified.
  --name
    optional    string    query    Name used for fuzzy search.
  --region_id
    optional    string    query    Region ID for query.
  --site_code
    optional    string    query    Site code.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC ListBandwidthPackageSites/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListBandwidthPackageSites/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  },
  "query": {
    "limit": 10,
    "marker": "f4bb2b35-438d-42a1-a281-76f30794a0b0",
    "name": "value",
    "region_id": "value",
    "site_code": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC ListBandwidthPackageSites/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  bandwidth_package_sites.[N].id
    string    Instance ID.
  bandwidth_package_sites.[N].site_code
    string    Site code.
  bandwidth_package_sites.[N].region_id
    string    Region ID.
  bandwidth_package_sites.[N].site_type
    string    Site type. The default type is region.
  bandwidth_package_sites.[N].name_cn
    string    Instance name.
  bandwidth_package_sites.[N].name_en
    string    Instance name.
  bandwidth_package_sites.[N].description
    string    Description. Angle brackets (<>) are not allowed.
  bandwidth_package_sites.[N].created_at
    string    Creation time. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  bandwidth_package_sites.[N].updated_at
    string    Update time. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  request_id
    string    Request ID.
  page_info.next_marker
    string    Backward pagination identifier.
  page_info.previous_marker
    string    Forward pagination identifier.
  page_info.current_count
    integer    Number of the resources in the current list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bandwidth_package_sites": [
    {
      "created_at": "2023-09-20T08:28:28Z",
      "description": "description",
      "id": "e3371202-7e85-4c16-bb4b-4e3c092734f7",
      "name_cn": "Site abc",
      "name_en": "site-abc",
      "region_id": "region-abc",
      "site_code": "region-abc",
      "site_type": "Region",
      "updated_at": "2023-09-20T08:28:28Z"
    }
  ],
  "page_info": {
    "current_count": 1
  },
  "request_id": "e3371202-7e85-4c16-bb4b-4e3c092734f7"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
