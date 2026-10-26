# ListGlobalConnectionBandwidths

This API is used to query the global connection bandwidth list.

Parameters **marker** and **limit** are used for pagination query. The two parameters take effect only when they are used together.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/gcb/gcbandwidths`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --admin_state.[N]
    optional    array<string>    query    Status used for listing global connection bandwidths.
    
    - **NORMAL**: The global connection bandwidth is available.
    - **FREEZED**: The global connection bandwidth is frozen.
  --binding_service.[N]
    optional    array<string>    query    Instance type used for listing global connection bandwidths.
    
    - **Cloud Connect**: cloud connection
    - **GEIP**: global EIP
    - **GCN**: central network
    - **GSN**: site network
  --charge_mode.[N]
    optional    array<string>    query    Billing option used for querying global connection bandwidths.
    - **bwd**: billed by bandwidth
    - **95**: standard 95th percentile bandwidth billing
    - **95avr**: average daily 95th percentile bandwidth billing
  --enterprise_project_id.[N]
    optional    array<string>    query    Enterprise project IDs.
  --id.[N]
    optional    array<string>    query    Resource ID. Multiple IDs can be queried.
  --instance_id.[N]
    optional    array<string>    query    Bound instance ID used for listing global connection bandwidths.
  --instance_type.[N]
    optional    array<string>    query    Instance type used for listing global connection bandwidths.
    
    - **Cloud Connect**: cloud connection
    - **GEIP**: global EIP
    - **GCN**: central network
    - **GSN**: site network
  --limit
    optional    integer    query    Number of records returned on each page.
    The value ranges from 1 to 2000.
  --marker
    optional    string    query    Pagination query information. You can obtain the **marker** values from the response of the last API call. You can enter the **marker** value of the previous page or the next page. If you enter the **marker** value of the previous page, the previous page will be queried. If you enter the **marker** value of the next page, the next page will be queried. During pagination query, the query criteria, including the filters, sorting criteria, and the **limit** value, cannot be modified.
  --name.[N]
    optional    array<string>    query    The resource name used for query. Multiple names can be specified for query.
  --type.[N]
    optional    array<string>    query    Bandwidth type used for listing global connection bandwidths.
    
    - **TrsArea**: cross-geographic-region bandwidth
    - **Area**: geographic-region bandwidth
    - **SubArea**: region bandwidth
    - **Region**: multi-city bandwidth
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC ListGlobalConnectionBandwidths/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListGlobalConnectionBandwidths/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "admin_state.[N]": [
      "value1"
    ],
    "binding_service.[N]": [
      "value1"
    ],
    "charge_mode.[N]": [
      "value1"
    ],
    "enterprise_project_id.[N]": [
      "value1"
    ],
    "id.[N]": [
      "value1"
    ],
    "instance_id.[N]": [
      "value1"
    ],
    "instance_type.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name.[N]": [
      "value1"
    ],
    "type.[N]": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC ListGlobalConnectionBandwidths/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "globalconnection_bandwidths": [
    {
      "binding_service": "CC",
      "bordercross": false,
      "charge_mode": "bwd",
      "created_at": "2024-01-24T08:26:41.914Z",
      "description": "description",
      "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
      "enable_share": false,
      "enterprise_project_id": "0c478f9e-73a4-4c45-b9bc-b2c3bfc0d4c0",
      "frozen": false,
      "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "instances": [],
      "local_site_code": "site-abc",
      "name": "name",
      "remote_site_code": "site-def",
      "size": 100,
      "sla_level": "Au",
      "spec_code_id": "",
      "tags": [],
      "type": "Region",
      "updated_at": "2024-01-24T08:26:41.914Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "XXX",
    "previous_marker": "XXX"
  },
  "request_id": "61126320a1802d5c6444f9d2d76526c2"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
