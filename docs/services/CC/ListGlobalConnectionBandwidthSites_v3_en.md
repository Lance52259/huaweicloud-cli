# ListGlobalConnectionBandwidthSites

This API is used to query the site list.

Parameters **marker** and **limit** are used for pagination query. The two parameters take effect only when they are used together.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/gcb/sites`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --id
    optional    array    query    Resource ID. Multiple IDs can be queried.
  --limit
    optional    integer    query    Number of records returned on each page.
    The value ranges from 1 to 2000.
  --marker
    optional    string    query    Pagination query information. You can obtain the **marker** values from the response of the last API call. You can enter the **marker** value of the previous page or the next page. If you enter the **marker** value of the previous page, the previous page will be queried. If you enter the **marker** value of the next page, the next page will be queried. During pagination query, the query criteria, including the filters, sorting criteria, and the **limit** value, cannot be modified.
  --name_cn
    optional    string    query    User-defined site information in Chinese.
  --name_en
    optional    string    query    User-defined site information in English.
  --site_code
    optional    string    query    Site code.
  --site_type
    optional    string    query    Site type.
    
    - **Area**: a geographic region site
    - **SubArea**: a region site
    - **Region**: a multi-city site
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC ListGlobalConnectionBandwidthSites/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListGlobalConnectionBandwidthSites/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  },
  "query": {
    "id": [
      "b30ce6ac-bc8f-02d3-6b43-175b950b0fc3"
    ],
    "limit": 10,
    "marker": "f4bb2b35-438d-42a1-a281-76f30794a0b0",
    "name_cn": "value",
    "name_en": "value",
    "site_code": "value",
    "site_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC ListGlobalConnectionBandwidthSites/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  site_infos.[N]
    array<string>    Site information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": "XXX",
    "previous_marker": "XXX"
  },
  "request_id": "61126320a1802d5c6444f9d2d76526c2",
  "site_infos": [
    {
      "created_at": "2024-01-24T08:26:41.914Z",
      "description": "description",
      "group_list": [
        {
          "description": "description",
          "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
        }
      ],
      "id": "5c2d5343-cde2-4a41-83ae-56b7f44d73b5",
      "name_cn": "Site abc",
      "name_en": "site-abc",
      "public_border_group": "center",
      "region_id": "region-abc",
      "service_list": "CC,GEIP",
      "site_code": "site-abc",
      "site_type": "Region",
      "updated_at": "2024-01-24T08:26:41.914Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
