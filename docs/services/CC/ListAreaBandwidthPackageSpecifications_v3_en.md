# ListAreaBandwidthPackageSpecifications

This API is used to query the specifications of bandwidth packages for communications across geographic regions.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/ccaas/bandwidth-packages/area-specifications`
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
  --local_area_id
    optional    array    query    ID of a geographic region for querying the list of bandwidth package specifications.
  --offset
    optional    integer    query    The index offset. The query starts from the next piece of data indexed by this parameter. This parameter is not required when you query the resources on the first page. The value in the response returned for querying the resources on the previous page will be included in this parameter for querying the resources on subsequent pages. This parameter is not available when **action** is set to **count**. If **action** is set to **filter**, the value must be a positive integer, and the default value is **0**.
  --remote_area_id
    optional    array    query    ID of another geographic region for querying the list of bandwidth package specifications.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC ListAreaBandwidthPackageSpecifications/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListAreaBandwidthPackageSpecifications/v3 --skeleton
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
    "local_area_id": [
      "value1"
    ],
    "offset": 1,
    "remote_area_id": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC ListAreaBandwidthPackageSpecifications/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
  page_info.next_marker
    string    Backward pagination identifier.
  page_info.previous_marker
    string    Forward pagination identifier.
  page_info.current_count
    integer    Number of the resources in the current list.
  area_specifications.[N]
    array<string>    List of bandwidth package specifications in a geographic region.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "area_specifications": [
    {
      "id": "XXX",
      "local_area_id": "area-abc",
      "remote_area_id": "area-abc",
      "spec_codes": [
        {
          "billing_mode": 1,
          "max_bandwidth": 100,
          "mim_bandwidth": 0,
          "spec_code": "bandwidth.abctoabc"
        }
      ]
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "XXX",
    "previous_marker": "XXX"
  },
  "request_id": "XXX"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
