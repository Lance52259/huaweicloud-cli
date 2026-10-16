# ListGlobalConnectionBandwidthSpecCodes

This API is used to query the line specification list. Fields in the response body of this API are controlled using a whitelist. They are left blank by default.

Parameters **marker** and **limit** are used for pagination query. The two parameters take effect only when they are used together.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/gcb/spec-codes`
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
  --level.[N]
    optional    array<string>    query    Bandwidth class.
    
    - **Pt**: Platinum
    - **Au**: Gold
    - **Ag**: Silver
  --limit
    optional    integer    query    Number of records returned on each page.
    The value ranges from 1 to 2000.
  --local_area
    optional    string    query    Local access point code included in the line specification.
  --marker
    optional    string    query    Pagination query information. You can obtain the **marker** values from the response of the last API call. You can enter the **marker** value of the previous page or the next page. If you enter the **marker** value of the previous page, the previous page will be queried. If you enter the **marker** value of the next page, the next page will be queried. During pagination query, the query criteria, including the filters, sorting criteria, and the **limit** value, cannot be modified.
  --remote_area
    optional    string    query    Remote access point code included in the line specification.
```

## Examples

1. Run `hcloud CC ListGlobalConnectionBandwidthSpecCodes/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListGlobalConnectionBandwidthSpecCodes/v3 --skeleton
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
    "level.[N]": [
      "value1"
    ],
    "limit": 1,
    "local_area": "value",
    "marker": "value",
    "remote_area": "value"
  }
}
```

```bash
hcloud CC ListGlobalConnectionBandwidthSpecCodes/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  "spec_codes": [
    {
      "created_at": "2024-01-24T08:26:41.914Z",
      "id": "5c2d5343-cde2-4a41-83ae-56b7f44d73b5",
      "level": "Ag",
      "local_area": "site-abc",
      "name_en": "DirectionalBandwidth",
      "name_zh": "DirectionalBandwidth",
      "remote_area": "site-def",
      "size": 2,
      "sku": "abc_def_ext_ag",
      "updated_at": "2024-01-24T08:26:41.914Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
