# ListBandwidthPackageLines

This API is used to query the bandwidth line list.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/ccaas/bandwidth-packages/lines`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --level
    optional    string    query    Bandwidth class for query.
  --limit
    optional    integer    query    Number of records returned on each page.
    The value ranges from 1 to 2000.
  --marker
    optional    string    query    Pagination query information. You can obtain the **marker** values from the response of the last API call. You can enter the **marker** value of the previous page or the next page. If you enter the **marker** value of the previous page, the previous page will be queried. If you enter the **marker** value of the next page, the next page will be queried. During pagination query, the query criteria, including the filters, sorting criteria, and the **limit** value, cannot be modified.
  --name
    optional    string    query    Name used for fuzzy search.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC ListBandwidthPackageLines/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListBandwidthPackageLines/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  },
  "query": {
    "level": "value",
    "limit": 10,
    "marker": "f4bb2b35-438d-42a1-a281-76f30794a0b0",
    "name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC ListBandwidthPackageLines/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  bandwidth_package_lines.[N].local_region_id
    string    Region ID.
  bandwidth_package_lines.[N].remote_region_id
    string    Region ID.
  bandwidth_package_lines.[N].local_site_code
    string    Site code.
  bandwidth_package_lines.[N].remote_site_code
    string    Site code.
  bandwidth_package_lines.[N].support_levels.[N]
    array<string>    List of supported classes.
  bandwidth_package_lines.[N].spec_codes.[N].level
    string    Bandwidth package class.
  bandwidth_package_lines.[N].spec_codes.[N].name_cn
    string    Instance name.
  bandwidth_package_lines.[N].spec_codes.[N].name_en
    string    Instance name.
  bandwidth_package_lines.[N].spec_codes.[N].spec_code
    string    Specification code of the bandwidth package.
  bandwidth_package_lines.[N].spec_codes.[N].max_bandwidth
    integer    Maximum bandwidth.
  bandwidth_package_lines.[N].spec_codes.[N].min_bandwidth
    integer    Minimum bandwidth.
  bandwidth_package_lines.[N].spec_codes.[N].support_billing_modes.[N]
    array<integer>    Billing mode of the bandwidth package on the Chinese mainland website or the International website.
    - **1**: yearly/monthly on the Chinese mainland website
    - **2**: yearly/monthly on the International website
    - **3**: pay-per-use on the Chinese mainland website
    - **4**: pay-per-use on the International website
    - **5**: 95th percentile bandwidth billing on the Chinese mainland website
    - **6**: 95th percentile bandwidth billing on the International website
    - **7**: daily 95th percentile bandwidth billing on the Chinese mainland website
    - **8**: daily 95th percentile bandwidth billing on the International website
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
  "bandwidth_package_lines": [],
  "page_info": {
    "current_count": 1
  },
  "request_id": "e3371202-7e85-4c16-bb4b-4e3c092734f7"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
