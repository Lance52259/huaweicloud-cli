# ListGlobalConnectionBandwidthSites

This API is used to query the site list.

Parameters **marker** and **limit** are used for pagination query. The two parameters take effect only when they are used together.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/gcb/sites`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --id.[N]
    optional    array<string>    query    Resource ID. Multiple IDs can be queried.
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

1. Run `hcloud CC ListGlobalConnectionBandwidthSites/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListGlobalConnectionBandwidthSites/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "id.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name_cn": "value",
    "name_en": "value",
    "site_code": "value",
    "site_type": "value"
  }
}
```

```bash
hcloud CC ListGlobalConnectionBandwidthSites/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
